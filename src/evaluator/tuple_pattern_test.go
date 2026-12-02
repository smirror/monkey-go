package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestTuplePatternEvaluation(t *testing.T) {
	for _, source := range []string{
		"match (40, 2) { (a, b) => a+b }",
		"match ((42,), some(true)) { ((x,), Some(true)) => x, _ => 0 }",
		"match (42,) { (a, b) => 0, (x,) => x }",
		"match [1, 2] { (a, b) => 0, _ => 42 }",
		"match (1, 2) { (x, 0) => x, (_, y) => y+40 }",
		"let x = 42; match (0,) { (x,) => x }; x",
		"let mut n = 0; let f = fn() { n += 1; (40, 2) }; match f() { (a,b) => a+b+n-1 }",
		"let f = match (42,true) { (x,_) => fn() { x } }; f()",
		"let f = fn() { match (42,true) { (x,_) => { return x; } }; 0 }; f()",
	} {
		t.Run(source, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, source), 42) })
	}
}

func TestTuplePatternMismatch(t *testing.T) {
	checkOperatorError(t, "match (1,) { (a,b) => a }", "non-exhaustive match")
}

func TestTuplePatternMacroScope(t *testing.T) {
	p := expandMacroProgram(t, "let m = macro(v) { match v { (x,y) => x+y } }; let x = 100; m((40,2))", object.NewEnvironment())
	testIntegerObject(t, Eval(p, object.NewEnvironment()), 42)
}

func TestDuplicateExpandedPatternFails(t *testing.T) {
	binder := &ast.Pattern{Kind: ast.BindingPattern, Name: &ast.Identifier{Value: "x"}}
	pattern := &ast.Pattern{Kind: ast.TuplePattern, Elements: []*ast.Pattern{binder, binder}}
	matched, failure := matchArmValue(pattern, &object.Tuple{}, object.NewEnvironment())
	if matched {
		t.Fatal("duplicate binder matched")
	}
	if _, ok := failure.(*object.Error); !ok {
		t.Fatal("missing duplicate binder diagnostic")
	}
}
