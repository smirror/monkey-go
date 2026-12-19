package conformance

import (
	"strings"
	"testing"
)

func TestScalarConformance(t *testing.T) {
	for _, tc := range ScalarCases() {
		t.Run(tc.Name, func(t *testing.T) {
			for _, x := range ScalarInputs() {
				result := compareChecked(t, tc.Source(x))
				if len(result.Diagnostics) == 0 && result.Value != nil {
					continue
				}
				if len(result.Diagnostics) != 1 {
					t.Fatalf("expected a value or one diagnostic for %d: %+v", x, result)
				}
				d := result.Diagnostics[0]
				if d.Kind != "runtime" || !strings.Contains(d.Message, "integer overflow") {
					t.Fatalf("unexpected failure for %d: %+v", x, d)
				}
			}
		})
	}
}
