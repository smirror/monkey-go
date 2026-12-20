package evaluator

import "testing"

func TestValueIndexCallStillExecutes(t *testing.T) {
	testIntegerObject(t, evalOperatorInput(t, "let a = [fn(x) { x }]; let i = 0; a[i](42)"), 42)
	testIntegerObject(t, evalOperatorInput(t, "let fs=[fn(x){x+1},fn(x){x+2}]; let i=0; let j=1; fs[i | j](40)"), 42)
	checkOperatorError(t, "let f = fn(x) { x }; f<i64,String>(1)", "explicit type arguments require static checking")
}
