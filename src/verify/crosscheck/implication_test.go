package crosscheck

import "testing"

func implicationFormula() formula {
	return formula{names: map[string]*term{
		"true": {sort: "Bool", value: one}, "false": {sort: "Bool", value: zero},
	}}
}

func TestImplicationOperands(t *testing.T) {
	for _, expr := range []string{"(=> true)", "(=> true false true)", "(=> false 0)", "(=> 0 true)"} {
		f := implicationFormula()
		if _, err := f.expression(expr, "Bool"); err == nil {
			t.Error("accepted", expr)
		}
	}
}

func TestImplication(t *testing.T) {
	for _, tc := range []struct {
		expr    string
		want    bool
		unknown bool
	}{
		{"(=> true true)", true, false}, {"(=> true false)", false, false},
		{"(=> false false)", true, false}, {"(=> false true)", true, false},
		{"(=> false (= (div 1 0) 0))", true, false}, {"(=> (= (div 1 0) 0) true)", true, false},
		{"(=> true (= (div 1 0) 0))", false, true}, {"(=> (= (div 1 0) 0) false)", false, true},
	} {
		f := implicationFormula()
		goal, err := f.expression(tc.expr, "Bool")
		if err != nil {
			t.Fatal(tc.expr, err)
		}
		f.goal = goal
		v, err := f.violation()
		if (err != nil) != tc.unknown || v != tc.want {
			t.Error(tc.expr, v, err)
		}
	}
}
