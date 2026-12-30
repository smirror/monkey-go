package evaluator

import "testing"

func TestTupleEvaluation(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"(42, true)", "(42, true)"},
		{"(42,)", "(42,)"},
		{"type((1,))", "TUPLE"},
		{"(1, true, \"x\").len()", "3"},
		{"(1, \"x\")[-1]", "x"},
		{"(1, \"x\")[2]", "None"},
		{"let f = fn(x) { (x, true) }; f(42)", "(42, true)"},
		{"let mut n = 0; let p = (n += 1, n += 1); p", "(1, 2)"},
		{"let f = fn() { (1, if (true) { return 42; }, 2) }; f()", "42"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestTuplePropagatesEvaluationError(t *testing.T) {
	checkOperatorError(t, "(1, 1 / 0)", "division by zero")
}
