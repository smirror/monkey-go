package verify

import (
	"context"
	"testing"
)

func TestSolverStatus(t *testing.T) {
	for _, tc := range []struct {
		input  string
		status Status
		valid  bool
	}{
		{"unsat\n", Verified, true}, {"sat", Failed, true}, {"unknown", Unknown, true},
		{"", Unknown, false}, {"unsat\n(error \"bad\")", Unknown, false}, {"unexpected", Unknown, false},
	} {
		got, err := parseStatus(tc.input)
		if got != tc.status || (err == nil) != tc.valid {
			t.Fatalf("%q: %v %v", tc.input, got, err)
		}
	}
}

func TestCancelledSolverNeverVerifies(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := Solve(ctx, Query{SMTLIB: "(assert false)\n"})
	if got.Status != Unknown || err == nil {
		t.Fatalf("cancelled: %+v %v", got, err)
	}
}
