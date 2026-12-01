package engine

import (
	"bytes"
	"monkey-go/object"
	"monkey-go/typecheck"
	"monkey-go/types"
	"strings"
	"testing"
)

func executeTypedWant(t *testing.T, s *Session, source, want string) Result {
	t.Helper()
	result := s.Execute("typed.mk", source)
	if len(result.Diagnostics) != 0 || result.Value == nil || result.Value.Inspect() != want {
		t.Fatalf("execute %q: value=%v diagnostics=%+v, want %q", source, result.Value, result.Diagnostics, want)
	}
	return result
}

func typedFailureWant(t *testing.T, s *Session, source, want string) {
	t.Helper()
	result := s.Execute("typed.mk", source)
	if result.Value != nil {
		t.Fatalf("unexpected value for %q: %v", source, result.Value)
	}
	for _, d := range result.Diagnostics {
		if strings.Contains(d.Message, want) && d.Span.Source != nil && d.Span.Source.Name == "typed.mk" {
			return
		}
	}
	t.Fatalf("want %q for %q, got %+v", want, source, result.Diagnostics)
}

func TestTypedExecutionLowering(t *testing.T) {
	s := NewSession(Options{Typed: true})
	result := executeTypedWant(t, s, "let n: f64 = 42; n", "42.0")
	if _, ok := result.Value.(*object.Float); !ok {
		t.Fatalf("checked numeric literal was not lowered: %T", result.Value)
	}
	executeTypedWant(t, s, "let id = fn[T](x: T) -> T { x }; id[i64](7)", "7")
	executeTypedWant(t, s, "id[String](\"text\")", "text")
	result = executeTypedWant(t, s, "id[f64](1)", "1.0")
	if _, ok := result.Value.(*object.Float); !ok {
		t.Fatal("explicit type application failed to lower literal fitting")
	}
	executeTypedWant(t, s, "let f = fn(lazy x: i64) -> i64 { 42 }; f(1 / 0)", "42")
	executeTypedWant(t, s, "let x = [1][0]; if (x == none()) { return 0; }; x + 1", "2")
	typedFailureWant(t, s, "if (1) { 2 }", "cannot assign i64 to Bool")
}

func TestTypedExecutionNoEffectsOnTypeFailure(t *testing.T) {
	var out bytes.Buffer
	s := NewSession(Options{Typed: true, Stdout: &out})
	executeTypedWant(t, s, "let mut x: i64 = 1;", "1")
	typedFailureWant(t, s, "print(42); x = 2; let x: i64 = \"bad\"; let hidden = macro() { 1 };", "cannot assign")
	if out.Len() != 0 {
		t.Fatalf("type failure executed output: %q", out.String())
	}
	executeTypedWant(t, s, "x", "1")
	typedFailureWant(t, s, "hidden()", "identifier not found")
	executeTypedWant(t, s, "let twice = macro(v) { v + v }; twice(x)", "2")
	typedFailureWant(t, s, "let twice = macro(v) { \"bad\" }; let bad: i64 = twice(1);", "cannot assign")
	executeTypedWant(t, s, "twice(x)", "2")
}

func TestTypedExecutionReconcilesPartialRuntimeState(t *testing.T) {
	var out bytes.Buffer
	s := NewSession(Options{Typed: true, Stdout: &out})
	executeTypedWant(t, s, "let mut x: i64 = 1; let read = fn() { x }; x", "1")
	typedFailureWant(t, s, "let next = macro(v) { v + 1 }; x = 2; print(x); let installed: String = \"yes\"; 1 / 0; let x = \"unexecuted\"; let missing = 3;", "division by zero")
	if out.String() != "2\n" {
		t.Fatalf("executed output not preserved: %q", out.String())
	}
	if typ, ok := s.LookupType("x"); !ok || !types.Equal(typ, types.I64) {
		t.Fatal("unexecuted shadow corrupted the visible type")
	}
	if typ, ok := s.LookupType("installed"); !ok || !types.Equal(typ, types.Text) {
		t.Fatal("executed binding type was lost")
	}
	if _, ok := s.LookupType("missing"); ok {
		t.Fatal("unexecuted declaration became visible")
	}
	executeTypedWant(t, s, "next(read())", "3")
	executeTypedWant(t, s, "let x: String = \"new\"; x", "new")
	executeTypedWant(t, s, "read()", "2")
	typedFailureWant(t, s, "missing", "identifier not found")
	executeTypedWant(t, s, "return 42; let skipped = 1;", "42")
	if _, ok := s.LookupType("skipped"); ok {
		t.Fatal("declaration after return became visible")
	}
}

func TestTypedExecutionReconcilesActualBranchAndMacroBinding(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let flag = true; if (flag) { let value = 1; } else { let value = \"s\"; }; ()", "()")
	executeTypedWant(t, s, "value + 1", "2")
	executeTypedWant(t, s, "let make = macro(name: ident) { let name: i64 = 7; }; make(exported)", "7")
	executeTypedWant(t, s, "exported + 1", "8")
	typedFailureWant(t, s, "let later = 1 / 0;", "division by zero")
	typedFailureWant(t, s, "later", "identifier not found")
}

func TestTypeAnalysisLoweringDoesNotMutateOriginal(t *testing.T) {
	result := AnalyzeTypes("lower.mk", "let id = fn[T](x: T) -> T { x }; let n: f64 = id[f64](1); n")
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	before := result.Analysis.Program.String()
	program, err := typecheck.LowerInterpreter(result)
	if err != nil {
		t.Fatal(err)
	}
	if before != result.Analysis.Program.String() || before == program.String() {
		t.Fatal("lowering did not create an independent erased AST")
	}
	if _, err := typecheck.LowerInterpreter(AnalyzeTypes("bad.mk", "1 + true")); err == nil {
		t.Fatal("lowered a rejected program")
	}
}
