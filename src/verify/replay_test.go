package verify

import (
	"context"
	"errors"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/conformance"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/vm"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type observed struct {
	result string
	column int // the fixtures are single-line programs
}

func checkedResult(t *testing.T, value object.Object, reports []diagnostic.Diagnostic) observed {
	t.Helper()
	if len(reports) == 0 {
		return observed{result: observedValue(t, value)}
	}
	d := reports[0]
	if len(reports) != 1 || d.Kind != diagnostic.Runtime {
		t.Fatal(reports)
	}
	switch {
	case strings.Contains(d.Message, "integer overflow"):
		return observed{"overflow", d.Span.Start.Column}
	case strings.Contains(d.Message, "division by zero"):
		return observed{"division by zero", d.Span.Start.Column}
	}
	t.Fatal(reports)
	return observed{}
}

func observedValue(t *testing.T, value object.Object) string {
	t.Helper()
	prefix := "i64:"
	if opt, ok := value.(*object.Option); ok {
		var present bool
		value, present = opt.Get()
		if !present {
			return "none"
		}
		prefix = "some:"
	}
	if _, ok := value.(*object.Integer); !ok {
		t.Fatalf("unexpected value %T", value)
	}
	return prefix + value.Inspect()
}

func scalarProgram(t *testing.T, source string) (*bytecode.Program, observed) {
	t.Helper()
	p, reports := compiler.Compile(engine.AnalyzeTypes("case.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	interp := engine.NewSession(engine.Options{Typed: true}).Execute("case.mk", source)
	stack := vm.Run(p)
	want := checkedResult(t, interp.Value, interp.Diagnostics)
	if got := checkedResult(t, stack.Value, stack.Diagnostics); got != want {
		t.Fatalf("%s: interpreter %+v, VM %+v", source, want, got)
	}
	return p, want
}

func nativeObservation(t *testing.T, cmd *exec.Cmd, p *bytecode.Program) observed {
	t.Helper()
	out, err := cmd.Output()
	line := strings.TrimSpace(string(out))
	if err == nil {
		if !strings.HasPrefix(line, "i64:") {
			t.Fatalf("invalid result %q", line)
		}
		return observed{result: line}
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return nativeFault(t, exit, line, p)
}

func nativeFault(t *testing.T, exit *exec.ExitError, line string, p *bytecode.Program) observed {
	t.Helper()
	kind := map[int]string{101: "overflow", 102: "division by zero", 103: "modulo by zero"}[exit.ExitCode()]
	if kind == "" {
		t.Fatalf("unexpected native exit %v: %s", exit, exit.Stderr)
	}
	pc, err := strconv.Atoi(line)
	if err != nil || pc < 0 {
		t.Fatalf("invalid fault pc %q", line)
	}
	// Replacement bodies have different source maps.
	if p == nil {
		return observed{result: kind}
	}
	if pc >= len(p.Spans) {
		t.Fatalf("invalid pc %d", pc)
	}
	return observed{kind, p.Spans[pc].Start.Column}
}

func replayNative(t *testing.T, path string, p *bytecode.Program) observed {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	dir := t.TempDir()
	obj, bin := filepath.Join(dir, "run.o"), filepath.Join(dir, "run")
	testCommand(t, exec.CommandContext(ctx, "llc", "-O2", "-filetype=obj", "-relocation-model=pic", path, "-o", obj))
	testCommand(t, exec.CommandContext(ctx, "cc", obj, "-o", bin))
	orc := nativeObservation(t, exec.CommandContext(ctx, "lli", "--jit-kind=orc", path), p)
	aot := nativeObservation(t, exec.CommandContext(ctx, bin), p)
	if orc != aot {
		t.Fatalf("%s: ORC %+v, AOT %+v", path, orc, aot)
	}
	return orc
}

// Bind the witness at the entry call without recompiling the function under test.
func withInput(t *testing.T, ir string, x int64) string {
	t.Helper()
	const call = "call i64 @fn0(i64 0)"
	if strings.Count(ir, call) != 1 {
		t.Fatal("expected one entry call")
	}
	return strings.Replace(ir, call, fmt.Sprintf("call i64 @fn0(i64 %d)", x), 1)
}

func compareNative(t *testing.T, body, ir string, x int64) observed {
	t.Helper()
	source := conformance.ScalarCase{Body: body}.Source(x)
	artifact(t, "witness.mk", source)
	p, want := scalarProgram(t, source)
	good := replayNative(t, artifact(t, "witness.ll", withInput(t, ir, x)), p)
	if good != want {
		t.Fatalf("input %d: expected %+v, got %+v", x, want, good)
	}
	return good
}

func (m mutation) replay(t *testing.T, ir, bad string) {
	t.Helper()
	x := m.witness
	want := compareNative(t, m.body, ir, x)
	other := replayNative(t, artifact(t, "witness-mutant.ll", withInput(t, bad, x)), nil)
	if other.result == want.result || other.result != m.wantMutant {
		t.Fatalf("input %d: expected mutant %s, got %s", x, m.wantMutant, other.result)
	}
	report := fmt.Sprintf("x=%d Interpreter/VM/ORC/AOT=%s column=%d mutant ORC/AOT=%s\n", x, want.result, want.column, other.result)
	artifact(t, "replay.txt", report)
	t.Log(report)
}
