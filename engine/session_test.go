package engine

import (
	"bytes"
	"errors"
	"monkey-go/diagnostic"
	"monkey-go/object"
	"strings"
	"testing"
)

func assertValue(t *testing.T, result Result, want string) {
	t.Helper()
	if len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
	if result.Value == nil {
		t.Fatal("missing value")
	}
	if got := result.Value.Inspect(); got != want {
		t.Fatalf("value = %q, want %q", got, want)
	}
}

func TestSessionRetainsVariablesClosuresAndMacros(t *testing.T) {
	s := NewSession(Options{})
	assertValue(t, s.Execute("first.mk", "let x = 40; x"), "40")
	s.Execute("macro.mk", "let twice = macro(value) { value + value; };")
	s.Execute("function.mk", "let add = fn(n) { x + twice(n) };")
	assertValue(t, s.Execute("last.mk", "add(1)"), "42")
}

func TestSessionArgumentsAndOutputAreIsolated(t *testing.T) {
	var firstOut, secondOut bytes.Buffer
	args := []string{"日本", "two words", ""}
	first := NewSession(Options{Stdout: &firstOut, Args: args})
	second := NewSession(Options{Stdout: &secondOut, Args: []string{"second"}})
	args[0] = "changed"
	assertValue(t, first.Execute("first.mk", "let emit = fn() { print(unwrap_or(args()[0], \"\")); }; emit()"), "null")
	assertValue(t, second.Execute("second.mk", "print(unwrap_or(args()[0], \"\"))"), "null")
	assertValue(t, first.Execute("first.mk", "len(args())"), "3")
	if firstOut.String() != "日本\n" || secondOut.String() != "second\n" {
		t.Fatalf("output leaked or args aliased: %q, %q", firstOut.String(), secondOut.String())
	}
	assertValue(t, first.Execute("first.mk", "print == print && args == args"), "true")
	assertValue(t, first.Execute("first.mk", "args() == args()"), "false")
	assertValue(t, first.Execute("first.mk", "let print = fn(x) { x }; print(42)"), "42")
	checkDiagnostic(t, second.Execute("second.mk", "emit()"), diagnostic.Runtime, "identifier not found: emit")
}

func TestSessionWithDefaultOptions(t *testing.T) {
	s := NewSession(Options{})
	assertValue(t, s.Execute("empty.mk", "args()"), "[]")
	assertValue(t, s.Execute("empty.mk", "print(1)"), "null")
	checkDiagnostic(t, s.Execute("args.mk", "args(1)"), diagnostic.Runtime, "wrong number of arguments")
	checkDiagnostic(t, s.Execute("args.mk", "args = 1"), diagnostic.Runtime, "identifier not found: args")
	result := s.Execute("empty.mk", "// empty")
	if result.Value != nil || len(result.Diagnostics) != 0 {
		t.Fatalf("empty source: %+v", result)
	}
}

func checkDiagnostic(t *testing.T, result Result, kind diagnostic.Kind, message string) diagnostic.Diagnostic {
	t.Helper()
	if result.Value != nil || len(result.Diagnostics) == 0 {
		t.Fatalf("expected diagnostic and no value: %+v", result)
	}
	got := result.Diagnostics[0]
	if got.Kind != kind {
		t.Fatalf("diagnostic kind = %s, want %s", got.Kind, kind)
	}
	if !strings.Contains(got.Message, message) {
		t.Fatalf("diagnostic = %q, want %q", got.Message, message)
	}
	return got
}

func TestSessionDiagnosticsAndRecovery(t *testing.T) {
	s := NewSession(Options{})
	s.Execute("setup.mk", "let x = 1; let fail = fn() { 1 / 0 };")
	syntax := checkDiagnostic(t, s.Execute("syntax.mk", "x = 2; let = 1"), diagnostic.Syntax, "expected next token")
	if syntax.Span.Source.Name != "syntax.mk" {
		t.Fatalf("incorrect syntax source: %+v", syntax.Span)
	}
	assertValue(t, s.Execute("next.mk", "x"), "1")
	runtime := checkDiagnostic(t, s.Execute("call.mk", "x = 3; fail()"), diagnostic.Runtime, "division by zero")
	if runtime.Span.Source.Name != "setup.mk" {
		t.Fatalf("incorrect runtime source: %+v", runtime.Span)
	}
	if len(runtime.Stack) != 1 || runtime.Stack[0].Span.Source.Name != "call.mk" {
		t.Fatalf("incorrect stack: %+v", runtime.Stack)
	}
	assertValue(t, s.Execute("next.mk", "x"), "3")
	checkDiagnostic(t, s.Execute("macro.mk", "let m = macro(a) { a }; m()"), diagnostic.Macro, "expects 1 arguments")
	assertValue(t, s.Execute("next.mk", "m(42)"), "42")
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestSessionPrintFailureProducesLocatedDiagnostic(t *testing.T) {
	s := NewSession(Options{Stdout: failedWriter{}})
	d := checkDiagnostic(t, s.Execute("print.mk", "print(42)"), diagnostic.IO, "write failed")
	if d.Span.Source.Name != "print.mk" {
		t.Fatalf("incorrect output error source: %+v", d.Span)
	}
}

func TestCheckDoesNotEvaluate(t *testing.T) {
	for _, source := range []string{"print(1); 1 / 0", "unknown()", "let m = macro(x) { x }; m(1)"} {
		if got := Check("check.mk", source); len(got) != 0 {
			t.Fatalf("unexpected check errors: %+v", got)
		}
	}
}

func TestCheckReportsLocatedDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		source string
		kind   diagnostic.Kind
	}{
		{"let = 1", diagnostic.Syntax},
		{"let m = macro(x) { x }; m()", diagnostic.Macro},
	} {
		reports := Check("check.mk", tc.source)
		assertCheckDiagnostics(t, reports, tc.kind)
	}
}

func assertCheckDiagnostics(t *testing.T, reports []diagnostic.Diagnostic, kind diagnostic.Kind) {
	t.Helper()
	if len(reports) == 0 {
		t.Fatal("missing check diagnostics")
	}
	for _, report := range reports {
		if report.Kind != kind || report.Span.Source.Name != "check.mk" {
			t.Fatalf("unexpected check diagnostic: %+v", report)
		}
	}
}

func TestCheckDoesNotShareMacros(t *testing.T) {
	if got := Check("check.mk", "let m = macro(x) { x }; m(1)"); len(got) != 0 {
		t.Fatalf("unexpected check errors: %+v", got)
	}
	if got := Check("next.mk", "m()"); len(got) != 0 {
		t.Fatalf("macro state leaked into fresh check: %+v", got)
	}
}

func TestUnlocatedMacroDiagnostic(t *testing.T) {
	got := macroDiagnostic(errors.New("unlocated"))
	if got.Kind != diagnostic.Macro || got.Message != "unlocated" {
		t.Fatalf("unexpected fallback diagnostic: %+v", got)
	}
}

func TestHostReceivesTypedObject(t *testing.T) {
	result := NewSession(Options{}).Execute("object.mk", "40 + 2")
	value, ok := result.Value.(*object.Integer)
	if !ok || value.Value != 42 {
		t.Fatalf("unexpected host value: %+v", result)
	}
}
