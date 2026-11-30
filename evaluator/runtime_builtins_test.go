package evaluator

import (
	"bytes"
	"io"
	"monkey-go/diagnostic"
	"testing"
)

func TestRuntimeEnvironmentBuiltins(t *testing.T) {
	var out bytes.Buffer
	arguments := []string{"日本", "two words"}
	env := NewRuntimeEnvironment(&out, arguments)
	arguments[0] = "changed"
	got := evalNamed(t, "runtime.mk", "let emit = fn() { print(unwrap_or(args()[0], \"\"), len(args())); }; emit()", env)
	if got != NULL {
		t.Fatalf("print returned %v", got)
	}
	if out.String() != "日本\n2\n" {
		t.Fatalf("unexpected session output: %q", out.String())
	}
	testIntegerObject(t, evalNamed(t, "runtime.mk", "let args = fn() { 42 }; args()", env), 42)
	testIntegerObject(t, evalOperatorInput(t, "len(args())"), 0)
	checkOperatorError(t, "args(1)", "wrong number of arguments to `args`. got=1, want=0")
}

type brokenPrintWriter struct{}

func (brokenPrintWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestRuntimeEnvironmentPrintFailure(t *testing.T) {
	env := NewRuntimeEnvironment(brokenPrintWriter{}, nil)
	err := runtimeError(t, evalNamed(t, "print.mk", "print(42)", env))
	if err.Kind != diagnostic.IO || err.Message != io.ErrClosedPipe.Error() {
		t.Fatalf("unexpected IO error: %+v", err)
	}
	if err.Span.Source.Name != "print.mk" {
		t.Fatalf("incorrect source: %+v", err.Span)
	}
}
