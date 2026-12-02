package engine

import (
	"bytes"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func executeTypedWant(t *testing.T, s *Session, source, want string) Result {
	t.Helper()
	result := s.Execute("typed.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("execute %q: diagnostics=%+v", source, result.Diagnostics)
	}
	if result.Value == nil {
		t.Fatalf("no value for %q", source)
	}
	if got := result.Value.Inspect(); got != want {
		t.Fatalf("execute %q: value=%q, want %q", source, got, want)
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
		if !strings.Contains(d.Message, want) {
			continue
		}
		if d.Span.Source == nil {
			t.Fatal("missing diagnostic source")
		}
		if d.Span.Source.Name != "typed.mk" {
			t.Fatal("unexpected diagnostic source")
		}
		return
	}
	t.Fatalf("want %q for %q, got %+v", want, source, result.Diagnostics)
}

func TestTypedExecutionLowering(t *testing.T) {
	s := NewSession(Options{Typed: true})
	result := executeTypedWant(t, s, "let n: f64 = 42; n", "42.0")
	if _, ok := result.Value.(*object.Float); !ok {
		t.Fatalf("checked numeric literal was not lowered: %T", result.Value)
	}
	executeTypedWant(t, s, "let id = fn(x) { x }; id(7)", "7")
	executeTypedWant(t, s, "id(\"text\")", "text")
	executeTypedWant(t, s, "let toFloat = fn(x: f64) -> f64 { x }; toFloat(1)", "1.0")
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
	assertSessionBindingType(t, s, "x", types.I64)
	assertSessionBindingType(t, s, "installed", types.Text)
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

func TestTypedExecutionSyntaxErrorDoesNotInstallMacros(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, "let hidden = macro() { 1 }; let = 2;", "expected next token")
	typedFailureWant(t, s, "hidden()", "identifier not found")
}

func TestDynamicSessionDoesNotExposeStaticTypes(t *testing.T) {
	s := NewSession(Options{})
	executeTypedWant(t, s, "let x = 1", "1")
	if _, ok := s.LookupType("x"); ok {
		t.Fatal("dynamic session exposed a static type")
	}
}

func TestTypedReconciliationFailsClosedOnUnknownHostBinding(t *testing.T) {
	s := NewSession(Options{Typed: true})
	s.env.Set("unexpected", &object.Integer{Value: 7})
	first := s.Execute("typed.mk", "let installed = 42; installed")
	if len(first.Diagnostics) != 1 {
		t.Fatal("expected boundary diagnostic")
	}
	if !strings.Contains(first.Diagnostics[0].Message, "unrecognized executed binding") {
		t.Fatal(first.Diagnostics)
	}
	if _, ok := s.LookupType("installed"); ok {
		t.Fatal("inconsistent session exposed a type")
	}
	value, ok := s.env.Get("installed")
	if !ok {
		t.Fatal("executed binding was rolled back")
	}
	if value.Inspect() != "42" {
		t.Fatal("executed binding was modified")
	}
	second := s.Execute("typed.mk", "let later = 1;")
	if len(second.Diagnostics) != 1 {
		t.Fatal("poisoned session did not fail closed")
	}
	if _, ok := s.env.Get("later"); ok {
		t.Fatal("poisoned session executed code")
	}
}

func assertSessionBindingType(t *testing.T, session *Session, name string, want *types.Type) {
	t.Helper()
	typ, ok := session.LookupType(name)
	if !ok {
		t.Fatalf("missing checked binding %s", name)
	}
	if !types.Equal(typ, want) {
		t.Fatalf("binding %s: got %v, want %v", name, typ, want)
	}
}

func TestTypedExplicitGenericExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let identity = fn[T](x: T) -> T { x }; identity[i64](42)", "42")
	executeTypedWant(t, s, "identity[String](\"text\")", "text")
	executeTypedWant(t, s, "let values = [1, 2]; let i = 1; values[i]", "2")
}

func TestTypedTaggedPatternExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "match some(42) { Some(x) => x, None => 0 }", "42")
}

func TestTypedExplicitGenericLiteralFitting(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let id = fn[T](x: T) -> T { x }; id[f64](42)", "42.0")
	executeTypedWant(t, s, "id[Array[f64]]([1, -2, 3.0])", "[1.0, -2.0, 3.0]")
	typedFailureWant(t, s, "let n = 1; id[f64](n)", "cannot assign i64 to f64")
	typedFailureWant(t, s, "id[f64](9007199254740993)", "not exactly representable")
	executeTypedWant(t, s, "id[i64](7)", "7")
}

func TestTypedGenericRecursionAndLazyCall(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let repeat = fn[T](x: T, n: i64) -> T { if (n == 0) { x } else { repeat[T](x, n - 1) } }; repeat[String](\"text\", 3)", "text")
	executeTypedWant(t, s, "let ignore = fn[T](lazy x: T, fallback: T) -> T { fallback }; ignore[i64](1 / 0, 42)", "42")
	executeTypedWant(t, s, "repeat[i64](7, 2)", "7")
}

func TestTypedMatchArmClosureRetainsPayload(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let make = fn(x: Option[i64]) -> fn()->i64 { match x { Some(v) => fn() { v }, None => fn() { 0 } } }; let getValue = make(some(42)); getValue()", "42")
	typedFailureWant(t, s, "match some(1) { Some(x) => x }", "non-exhaustive match")
	executeTypedWant(t, s, "getValue()", "42")
}
