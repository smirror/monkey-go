package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestStableBindingNarrowing(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let x = [1][0]; if (x != none()) { x + 2 } else { 0 }", "i64"},
		{"let x = [1][0]; if (none() == x) { 0 } else { x + 2 }", "i64"},
		{"let x = [1][0]; if (x == none()) { return 0; }; x + 2", "i64"},
		{"let x = [1][0]; if (!(x != none())) { return 0; }; x + 2", "i64"},
		{"let x = [1][0]; x != none() && x > 0", "Bool"},
		{"let f=fn(x:i64 | None)->i64 { let h={if(x==none()){return 0;}else{1}:1,2:x+1};h.len() }; f(1)", "i64"},
		{"let x = [1][0]; x == none() || x > 0", "Bool"},
		{"let x = [1][0]; let y = [2][0]; if (x != none() && y != none()) { x + y } else { 0 }", "i64"},
		{"let x = [1][0]; let y = [2][0]; if (x == none() || y == none()) { return 0; }; x + y", "i64"},
		{"let f = fn(x: i64 | None) -> i64 { if (x == none()) { return 0; }; x + 2 }; f(none())", "i64"},
		{"let x = [1][0]; if (x != none()) { let f = fn() { x + 2 }; f() } else { 0 }", "i64"},
		{"let x = [1][0]; while x != none() { x + 2; break; }", "Unit"},
		{"let x: Option[i64] = none(); if (!x.isSome()) { let absent: None = x; 0 } else { x.unwrapOr(0) }", "i64"},
		{"let r: Result[i64, String] = ok(1); if (r.isOk()) { let s: Result[i64, Never] = r; s.unwrapOr(0) } else { let e: Result[Never, String] = r; 0 }", "i64"},
		{"let r: Result[i64, String] = err(\"x\"); if (r.isOk()) { r.errorValue() } else { r.errorValue() }", "Union[Option[Never],Option[String]]"},
		{"let x: Option[i64] | None = [1].get(0); if (x.isSome()) { x.unwrapOr(0) } else { 0 }", "i64"},
		{"let x = if (true) { some(1) } else { none() }; x.unwrapOr(0)", "i64"},
		{"let x = [1][0]; if (x != none()) { x + 1 } else { return 0; }; x + 2", "i64"},
		{"let x = [1][0]; if (true) { if (x == none()) { return 0; }; () }; x + 2", "i64"},
		{"let x = [1][0]; if (false) { () } else { if (x == none()) { return 0; }; () }; x + 2", "i64"},
		{"let x = [1][0]; true && (x != none()); false || (x == none())", "Bool"},
		{"let x = [1][0]; false && (x != none()); true || (x == none())", "Bool"},
		{"let x = [1][0]; if ([1].get(0).isSome()) { 1 } else { 0 }", "i64"},
		{"let f = fn(x) { if (x == none()) { true } else { false } }; f(1)", "Bool"},
		{"let r: Result[i64,String] | Result[Bool,i64] = ok(1); if (r.isOk()) { 0 } else { 1 }; r.errorValue()", "Option[Union[String,i64]]"},
		{"let x: Option[i64] | Option[String] = some(1); if (x.isSome()) { 1 } else { 0 }; x.unwrapOr(0)", "Union[String,i64]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestNarrowingRejectsUnstableOrUnguardedReads(t *testing.T) {
	for _, source := range []string{
		"let x = [1][0]; x + 1",
		"let x = [1][0]; if (x != none()) { x + 1 }; x + 1",
		"let mut x: i64 | None = 1; if (x != none()) { x + 1 } else { 0 }",
		"let mut x: i64 | None = 1; let clear = fn() { x = none() }; if (x != none()) { clear(); x + 1 } else { 0 }",
		"let f = fn(lazy x: i64 | None) { if (x != none()) { x + 1 } else { 0 } }; f(1)",
		"if ([1][0] != none()) { [1][0] + 1 } else { 0 }",
		"let x = [1][0]; let none = fn() { 1 }; if (x != none()) { x + 1 } else { 0 }",
		"let x = [1][0]; if (x != none()) { let x = [2][0]; x + 1 } else { 0 }",
		"let x = [1][0]; while x != none() { x + 1; break; } x + 1",
		"let x = [1][0]; let f = fn() { if (x == none()) { return 0; }; x + 1 }; x + 1",
		"let x = [1][0]; let f = fn(lazy y: i64) { 0 }; f(if (x == none()) { return 0; } else { 1 }); x + 1",
		"let x = [1][0]; let y = [2][0]; if (x != none() || y != none()) { x + y } else { 0 }",
	} {
		t.Run(source, func(t *testing.T) { reject(t, source, "operator + is not defined") })
	}
	reject(t, "let x: Option[i64] = some(1); if (x.isSome()) { x + 1 } else { 0 }", "operator + is not defined")
}

func TestNarrowingChangesReadNotBinding(t *testing.T) {
	result := engine.AnalyzeTypes("typed.mk", "let x = [1][0]; if (x == none()) { return 0; }; x")
	if len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
	if result.Next == nil {
		t.Fatal("missing accepted state")
	}
	program := result.Analysis.Program
	decl := program.Statements[0].(*ast.LetStatement)
	read := program.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	id := result.Analysis.Declarations[decl.Name]
	if got := typecheck.Display(result.Analysis.Types[read]); got != "i64" {
		t.Fatalf("read type = %s", got)
	}
	if got := typecheck.Display(result.Analysis.BindingTypes[id]); got != "Union[None,i64]" {
		t.Fatalf("binding type = %s", got)
	}
	typ, ok := result.Next.Lookup("x")
	if !ok {
		t.Fatal("missing persistent binding")
	}
	if typecheck.Display(typ) != "Union[None,i64]" {
		t.Fatal("a local fact escaped into persistent session types")
	}
}
