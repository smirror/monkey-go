package verify

import (
	"context"
	"strings"
	"testing"
)

func TestDomainSolverErrorsAreNotProofs(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	q := Query{SMTLIB: "(assert true)\n"}
	if got := assessDomain(t.Context(), q); got.Status != Unknown || !strings.Contains(got.Detail, "Z3 failed") {
		t.Fatalf("missing solver: %+v", got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := assessDomain(ctx, q); got.Status != Timeout || got.Detail != context.Canceled.Error() {
		t.Fatalf("interrupted domain probe: %+v", got)
	}
}
