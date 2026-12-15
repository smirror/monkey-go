package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"testing"
)

func TestTaggedMatchValues(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
	}{
		{"match some(42) { Some(x) => x, None => 0 }", 42},
		{"match some(none()) { Some(Some(x)) => x, Some(None) => 42, None => 0 }", 42},
		{"match err(\"bad\") { Ok(_) => 0, Err(e) => e.len() }", 3},
		{"match ok(42) { Err(_) => 0, Ok(x) => x }", 42},
		{"match 42 { Some(_) => 0, x => x }", 42},
		{"match 42 { Err(_) => 0, _ => 42 }", 42},
		{"match none() { Some(_) => 0, None => 42 }", 42},
		{"let mut n = 0; let f = fn() { n += 1; some(42) }; match f() { None => 0, Some(x) => x }; n", 1},
		{"let x = 42; match some(0) { Some(x) => x, None => 0 }; x", 42},
		{"let f = fn() { match some(42) { Some(x) => { return x; }, None => 0 }; 0 }; f()", 42},
		{"let mut n = 0; for x in [some(1), none(), some(1)] { match x { Some(v) => { n += v; }, None => { break; } } } n", 1},
		{"let f = match some(42) { Some(v) => fn() { v }, None => fn() { 0 } }; f()", 42},
	} {
		t.Run(tc.source, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, tc.source), tc.want) })
	}
}

func TestMatchDiagnosticsAndExit(t *testing.T) {
	checkOperatorError(t, "match 1 { Some(_) => 0 }", "non-exhaustive match")
	checkOperatorError(t, "match (1 / 0) { _ => 0 }", "division by zero")
	checkOperatorError(t, "match some(1) { Some(x) => { x = 2; }, None => 0 }", "cannot assign to immutable binding: x")
}

func TestConditionalPatternsUnchecked(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
	}{
		{"if let Some(v)=42 {v} else {7}", 7},
		{"let mut n=0; while let Some(x)=[4,5].get(n) {n+=1}; n", 2},
		{"let mut n=0; while let false=(n>0) {n+=1}; n", 1},
	} {
		testIntegerObject(t, evalOperatorInput(t, tc.source), tc.want)
	}
	checkOperatorError(t, "while let Some(x)=some(1/0) {x}", "division by zero")
	checkOperatorError(t, "while let Some(x)=some(1) {x=2}", "cannot assign to immutable binding: x")
	source := "let m=macro(v){while let Some(x)=v {return x}}; let x=41; fn read(){m(some(x+1));0}; read()"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(program, object.NewEnvironment()), 42)
}

func TestMacroMatchBindings(t *testing.T) {
	source := "let m = macro(x) { match x { Some(v) => v, None => 0 } }; let v = 1; m(some(42))"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(program, object.NewEnvironment()), 42)
}

func TestUnknownPatternDoesNotMatch(t *testing.T) {
	pattern := &ast.Pattern{Kind: ast.PatternKind(255)}
	matched, failure := matchValue(pattern, &object.Integer{Value: 1}, object.NewEnvironment())
	if failure != nil {
		t.Fatal(failure)
	}
	if matched {
		t.Fatal("unknown pattern matched")
	}
}
