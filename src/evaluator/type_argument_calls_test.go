package evaluator

import "testing"

func TestValueIndexCallStillExecutes(t *testing.T) {
	testIntegerObject(t, evalOperatorInput(t, "let a = [fn(x) { x }]; let i = 0; a[i](42)"), 42)
	checkOperatorError(t, "let f = fn(x) { x }; f[i64,String](1)", "explicit type arguments require static checking")
}

func TestBracketCallsWithValueCoordinates(t *testing.T) {
	const setup = "let fs = [fn(x){x+1}, fn(x){x+2}]; let i=0; let j=1; "
	for _, expr := range []string{
		"fs[i | j](40)",
		"(fs[i | j])(40)",
		"fs[(i | j) | i](40)",
		"let table = {1: fn(x){x+2}}; table[i | j](40)",
		"let grid = [fs]; grid[i,i | j](40)",
		"let keys = [[0,1]]; fs[keys[i,j]](40)",
		"let some = fs; some[i | j](40)",
	} {
		t.Run(expr, func(t *testing.T) {
			testIntegerObject(t, evalOperatorInput(t, setup+expr), 42)
		})
	}
	checkOperatorError(t, setup+"fs[i | missing](40)", "identifier not found: missing")
}

func TestUncheckedTypeArgumentsOnCallables(t *testing.T) {
	for _, src := range []string{
		"let f = fn(x){x}; f[i64 | None](1)",
		"let f = fn(x){x}; f[HashMap[String,i64]]({})",
		"some[i64 | None](1)",
	} {
		checkOperatorError(t, src, "explicit type arguments require static checking")
	}
}
