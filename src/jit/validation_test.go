package jit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"monkey-go/src/bytecode"
	"monkey-go/src/engine"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func TestInvalidNativeStack(t *testing.T) {
	for _, ops := range [][]bytecode.Opcode{
		{bytecode.Pop}, {bytecode.Binary}, {bytecode.Constant, bytecode.Binary},
		{bytecode.Load}, {bytecode.Store}, {bytecode.Bind}, {bytecode.Return},
		{bytecode.Constant, bytecode.Not}, {bytecode.Constant, bytecode.Constant},
		{bytecode.ForNext}, {bytecode.Constant, bytecode.ForEnter},
		{bytecode.CallValue}, {bytecode.Constant, bytecode.CallValue},
	} {
		var ins []bytecode.Instruction
		for _, op := range ops {
			ins = append(ins, bytecode.Instruction{Op: op})
		}
		ins = append(ins, bytecode.Instruction{Op: bytecode.Halt})
		code, err := bytecode.Encode(ins)
		if err != nil {
			t.Fatal(err)
		}
		p := &bytecode.Program{Code: code, Slots: 1, Spans: make([]token.Span, len(ins)), Version: bytecode.Version,
			Constants: []bytecode.Literal{{Kind: types.Integer}}}
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
		if _, err := lowerProgram(p); err == nil {
			t.Fatalf("accepted invalid stack %v", ops)
		}
	}
}

// Exercise the process protocol separately from LLVM availability and code generation.
func TestRunnerProtocol(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires a POSIX shell")
	}
	dir := t.TempDir()
	command := filepath.Join(dir, "lli")
	t.Setenv("PATH", dir)
	checked := engine.AnalyzeTypes("source.mk", "1+2")
	if _, err := Run(t.Context(), "", checked); err == nil {
		t.Fatal("accepted missing lli")
	}
	for _, tc := range []struct{ output, status, want string }{
		{"i64:3", "0", "3"}, {"unit", "0", "()"}, {"bool:0", "0", "false"}, {"bool:1", "0", "true"},
		{"i64:invalid", "0", "invalid JIT result"}, {"unexpected", "0", "invalid JIT result"},
		{"2", "101", "source.mk:1:2"}, {"-1", "102", "invalid JIT fault location"},
		{"pc", "103", "invalid JIT fault location"}, {"", "7", "exit status 7"},
	} {
		script := "#!/bin/sh\n[ \"$1\" = --jit-kind=orc ] && [ -s \"$2\" ] || exit 77\necho '" + tc.output + "'\nexit " + tc.status + "\n"
		if err := os.WriteFile(command, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		v, err := Run(t.Context(), "", checked)
		if err != nil {
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%+v: %v", tc, err)
			}
			continue
		}
		if v.Inspect() != tc.want {
			t.Fatal(tc, v)
		}
	}
}

func TestNativeFaultWithoutSource(t *testing.T) {
	p := &bytecode.Program{Spans: []token.Span{{}}}
	if !errors.Is(sourceFault(p, "0", ErrOverflow), ErrOverflow) {
		t.Fatal("lost overflow")
	}
	v, err := decodeResult("none")
	if err != nil || v != nil {
		t.Fatal(v, err)
	}
}
