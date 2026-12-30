package evaluator

import "testing"

func TestOrderedHashEntries(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`{"b":1,"a":2,"b":3}.entries()`, "[(a, 2), (b, 3)]"},
		{`let mut n=0;let h={(n+=1):(n+=1),(n+=1):(n+=1)};(h.entries(),n)`, "([(1, 2), (3, 4)], 4)"},
	} {
		if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
			t.Fatalf("%s: %s", tc.source, got)
		}
	}
}
