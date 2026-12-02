package evaluator

import "testing"

func TestValueIndexCallStillExecutes(t *testing.T) {
	testIntegerObject(t, evalOperatorInput(t, "let a = [fn(x) { x }]; let i = 0; a[i](42)"), 42)
	checkOperatorError(t, "let f = fn(x) { x }; f[i64,String](1)", "explicit type arguments require static checking")
}
