package evaluator

import (
	"testing"
)

func TestEvalValueSlices(t *testing.T) {
	for _, input := range []string{
		"[1,2,3,4][1:3] == [2,3]",
		`[[1,2]][0][:] == [1,2]`,
		`[[1,2]][4][1/0:] == none()`,
		`[1,2;3,4][:,1:] == [2;4]`,
		`[1,2;3,4][1:,:1] == [3;]`,
		"[1,2,3,4][-3:-1] == [2,3]",
		"[1,2,3,4][:2] == [1,2]",
		"[1,2,3,4][2:] == [3,4]",
		"[1,2,3,4][:] == [1,2,3,4]",
		"[1,2,3,4][3:1] == []",
		"[1,2][-999:999] == [1,2]",
		"\"a日本🙂z\"[1:-1] == \"日本🙂\"",
		"\"a日本\"[:] == \"a日本\"",
		"\"日本\"[2:1] == \"\"",
		"let mut n=0; let a=fn(){n=n*10+1;[1,2]}; let lo=fn(){n=n*10+2;0}; let hi=fn(){n=n*10+3;1}; a()[lo():hi()] == [1] && n==123",
		"let mut state=1; let read=fn(){state}; let a=[read]; let b=a[:]; state=42; b.get(0).unwrapOr(read)()==42",
	} {
		t.Run(input, func(t *testing.T) { testBooleanObject(t, evalOperatorInput(t, input), true) })
	}
}

func TestEvalSliceFailures(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"42[:]", "cannot slice *object.Integer; expected Array or String"},
		{"[1,2][true:]", "slice endpoint must be i64"},
		{"\"abc\"[:false]", "slice endpoint must be i64"},
		{"[1,2][1/0:]", "division by zero"},
		{"[1,2][:,:]", "two-axis slice requires Matrix, got *object.Array"},
		{"[1;2][:,true:]", "slice endpoint must be i64"},
		{"[1;2][1/0:,true:]", "division by zero"},
		{"[1,2][:1/0]", "division by zero"},
		{"missing[:]", "identifier not found: missing"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.message) })
	}
}
