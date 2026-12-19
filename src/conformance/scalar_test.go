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
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Kind != "runtime" || !strings.Contains(result.Diagnostics[0].Message, "integer overflow") {
					t.Fatalf("invalid fixture for %d: %+v", x, result)
				}
			}
		})
	}
}
