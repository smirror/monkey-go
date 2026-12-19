package conformance

import (
	"math"
	"strings"
	"testing"
)

func TestScalarConformance(t *testing.T) {
	for _, tc := range ScalarCases() {
		t.Run(tc.Name, func(t *testing.T) {
			for _, x := range ScalarInputs() {
				result := compareChecked(t, tc.Source(x))
				checkScalarResult(t, x, result)
			}
		})
	}
}

func checkScalarResult(t *testing.T, x int64, result Outcome) {
	t.Helper()
	if len(result.Diagnostics) == 0 && result.Value != nil {
		return
	}
	if len(result.Diagnostics) != 1 {
		t.Fatalf("expected a value or one diagnostic for %d: %+v", x, result)
	}
	d := result.Diagnostics[0]
	known := strings.Contains(d.Message, "integer overflow") || strings.Contains(d.Message, "division by zero")
	if d.Kind != "runtime" || !known {
		t.Fatalf("unexpected failure for %d: %+v", x, d)
	}
}

func TestScalarFirstFailure(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{"(x+1)+(1/0)", "integer overflow"},
		{"(1/0)+(x+1)", "division by zero"},
		{"1 / (x+1)", "integer overflow"},
		{"if 1/x == 1 {1/0} else {x+1}", "integer overflow"},
	} {
		source := ScalarCase{Body: tc.expression}.Source(math.MaxInt64)
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, tc.want) {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}
