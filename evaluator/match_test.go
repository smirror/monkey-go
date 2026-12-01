package evaluator

import (
	"monkey-go/object"
	"testing"
)

func TestMatchValueAndControl(t *testing.T) {
	for _, tc := range []struct{ source string; want int64 }{
		{"match some(42) { Some(x) => x, None => 0 }", 42},
		{"match some(none()) { Some(Some(x)) => x, Some(None) => 42, None => 0 }", 42},
		{"match err(\"bad\") { Ok(_) => 0, Err(e) => len(e) }", 3},
		{"match 1.0 { 1 => 42, _ => 0 }", 42},
		{"match -1 { -1.0 => 42, _ => 0 }", 42},
		{"let mut n = 0; let f = fn() { n += 1; some(42) }; match f() { None => 0, Some(x) => x }; n", 1},
		{"let x = 42; match some(0) { Some(x) => x, None => 0 }; x", 42},
		{"let f = fn() { match some(42) { Some(x) => { return x; }, None => 0 }; 0 }; f()", 42},
		{"let mut n = 0; for x in [some(1), none(), some(1)] { match x { Some(v) => { n += v; }, None => { break; } } } n", 1},
	} {
		t.Run(tc.source, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, tc.source), tc.want) })
	}
	checkOperatorError(t, "match 1 { 2 => 0 }", "non-exhaustive match")
}

func TestMacroMatchBindings(t *testing.T) {
	source := "let m = macro(x) { match x { Some(v) => v, None => 0 } }; let v = 1; m(some(42))"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(program, object.NewEnvironment()), 42)
}
