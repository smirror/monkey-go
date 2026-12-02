package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"testing"
)

func TestLiteralFitting(t *testing.T) {
	for _, source := range []string{
		"let x: f64 = 42; x",
		"let x: f64 = -42; x",
		"let x: f64 = 9007199254740992; x",
		"let f = fn(x: f64) -> f64 { x }; f(2)",
		"let f = fn(lazy x: f64) -> f64 { x }; f(2)",
		"let f = fn() -> f64 { return 2; }; f()",
		"let x: f64 = if (true) { 1 } else { 2 }; x",
		"let mut x: f64 = 0.0; x = 1; x",
		"let x = 1; x + 2.0",
	} {
		t.Run(source, func(t *testing.T) { checkType(t, source, "f64") })
	}
	checkType(t, "let a: Array[f64] = [1, -2, 3.0]; a", "Array[f64]")
}

func TestNumericFittingRejectsNonLiteralsAndRounding(t *testing.T) {
	for _, source := range []string{
		"let x = 1; let y: f64 = x; y",
		"let x: f64 = 1 + 2; x",
		"let x = 1; let y: f64 = -x; y",
	} {
		t.Run(source, func(t *testing.T) { reject(t, source, "cannot assign i64 to f64") })
	}
	reject(t, "let x: f64 = 9007199254740993; x", "not exactly representable")
	reject(t, "let x: f64 = -9007199254740993; x", "not exactly representable")
}

func TestCheckedLiteralRetainsSourceAndTargetType(t *testing.T) {
	result := engine.AnalyzeTypes("typed.mk", "let x: f64 = 42; x")
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	decl := result.Analysis.Program.Statements[0].(*ast.LetStatement)
	literal := decl.Value.(*ast.IntegerLiteral)
	if literal.Value != 42 {
		t.Fatal("literal value was rewritten during analysis")
	}
	if !types.Equal(result.Analysis.Types[literal], types.F64) {
		t.Fatal("missing contextual literal type for future lowering")
	}
}

func TestBooleanConditions(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"true && false", "Bool"},
		{"false || true", "Bool"},
		{"!true", "Bool"},
		{"let f = fn(x) { !x }; f(true)", "Bool"},
		{"if (true) { 1 } else { 0 }", "i64"},
		{"while false { break; }", "Unit"},
		{"true && if (true) { return 42; }; 0", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestConditionsRejectTruthiness(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"if (1) { 2 }", "cannot assign i64 to Bool"},
		{"if (none()) { 2 }", "cannot assign None to Bool"},
		{"while 1 { break; }", "cannot assign i64 to Bool"},
		{"!()", "cannot assign Unit to Bool"},
		{"true && 1", "cannot assign i64 to Bool"},
		{"1 || false", "cannot assign i64 to Bool"},
		{"let f = fn(x) { !x }; f(1)", "cannot assign i64 to Bool"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}
