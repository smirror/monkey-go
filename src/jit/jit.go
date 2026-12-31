// Package jit is an experimental LLVM ORC execution path for a bounded,
// checked scalar bytecode subset. It never evaluates the source AST.
package jit

import (
	"context"
	"errors"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

var (
	ErrOverflow       = errors.New("JIT integer overflow")
	ErrDivisionByZero = errors.New("JIT division by zero")
	ErrModuloByZero   = errors.New("JIT modulo by zero")
)

// Lower reuses checked bytecode compilation before selecting the supported
// subset. Unsupported programs are rejected rather than run by another engine.
func Lower(checked *typecheck.Result) (string, error) {
	ir, _, err := compileIR(checked)
	return ir, err
}

func compileIR(checked *typecheck.Result) (string, *bytecode.Program, error) {
	program, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		return "", nil, fmt.Errorf("compile: %s", reports[0].Message)
	}
	ir, err := lowerProgram(program)
	return ir, program, err
}

// Run uses LLVM's lli with ORC in an isolated child process. The executable
// must be trusted and installed separately; LLVM is not a Go build dependency.
// Callers should supply a deadline. This is a correctness PoC, not an
// in-process JIT or a production sandbox.
func Run(ctx context.Context, lli string, checked *typecheck.Result) (object.Object, error) {
	ir, program, err := compileIR(checked)
	if err != nil {
		return nil, err
	}
	if lli == "" {
		lli, err = exec.LookPath("lli")
		if err != nil {
			return nil, err
		}
	}
	dir, err := os.MkdirTemp("", "monkey-orc-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "program.ll")
	if err := os.WriteFile(path, []byte(ir), 0600); err != nil {
		return nil, err
	}
	return runNative(ctx, exec.CommandContext(ctx, lli, "--jit-kind=orc", path), program)
}

func runNative(ctx context.Context, cmd *exec.Cmd, program *bytecode.Program) (object.Object, error) {
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		var exited *exec.ExitError
		if errors.As(err, &exited) {
			fault := map[int]error{101: ErrOverflow, 102: ErrDivisionByZero, 103: ErrModuloByZero}[exited.ExitCode()]
			if fault != nil {
				return nil, sourceFault(program, string(out), fault)
			}
			return nil, fmt.Errorf("%s: %w: %s", filepath.Base(cmd.Path), err, strings.TrimSpace(string(exited.Stderr)))
		}
		return nil, err
	}
	return decodeResult(strings.TrimSpace(string(out)))
}

type nativeFault struct {
	name     string
	position token.Position
	cause    error
}

func (f *nativeFault) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", f.name, f.position.Line, f.position.Column, f.cause)
}

func (f *nativeFault) Unwrap() error { return f.cause }

func sourceFault(program *bytecode.Program, out string, fault error) error {
	pc, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return fmt.Errorf("invalid JIT fault location %q", out)
	}
	if pc < 0 || pc >= len(program.Spans) {
		return fmt.Errorf("invalid JIT fault location %q", out)
	}
	span := program.Spans[pc]
	if span.Source == nil {
		return fault
	}
	return &nativeFault{name: span.Source.Name, position: span.Start, cause: fault}
}

func decodeResult(out string) (object.Object, error) {
	switch out {
	case "none":
		return nil, nil
	case "unit":
		return &object.Unit{}, nil
	case "bool:0":
		return &object.Boolean{Value: false}, nil
	case "bool:1":
		return &object.Boolean{Value: true}, nil
	}
	if value, ok := strings.CutPrefix(out, "i64:"); ok {
		n, err := strconv.ParseInt(value, 10, 64)
		if err == nil {
			return &object.Integer{Value: n}, nil
		}
	}
	return nil, fmt.Errorf("invalid JIT result: %q", out)
}
