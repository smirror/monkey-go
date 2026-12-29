package verify_test

import (
	"context"
	"os/exec"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/verify"
)

func TestAssessmentWithoutSolver(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, tc := range []struct {
		name, src string
		opts      verify.Options
		want      verify.Status
	}{
		{"missing", `fn f(){1}`, verify.Options{Function: "g"}, verify.Unsupported},
		{"incomplete", `?x`, verify.Options{Function: "f"}, verify.Unsupported},
		{"no contract", `fn f(){1}`, verify.Options{Function: "f"}, verify.NoContract},
		{"no solver", `fn f()->i64 ensures(r){r==1}{1}`, verify.Options{Function: "f"}, verify.Unavailable},
		{"duplicate", `fn f(x:i64)->i64 requires{x>0} ensures(r){r>0}{x}`, verify.Options{Function: "f", Requires: "f"}, verify.Unsupported},
		{"non-boolean requirement", `fn pre(x:i64){x};fn f(x:i64)->i64 ensures(r){r==x}{x}`, verify.Options{Function: "f", Requires: "pre"}, verify.Unsupported},
		{"with domain", `fn f(x:i64)->i64 requires{x>0} ensures(r){r>0}{x}`, verify.Options{Function: "f"}, verify.Unavailable},
		{"bad predicate", `fn f(){1}`, verify.Options{Function: "f", Ensures: "missing"}, verify.Unsupported},
	} {
		got := verify.Assess(t.Context(), engine.AnalyzeTypes("a.mk", tc.src), tc.opts)
		if got.Status != tc.want {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := verify.Assess(ctx, nil, verify.Options{}); got.Status != verify.Timeout {
		t.Fatal(got)
	}
}
func TestAssessmentDistinguishesVacuity(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		t.Skip("requires z3")
	}
	for _, tc := range []struct {
		pre, expr string
		want      verify.Status
	}{
		{"x>0", "x", verify.Verified}, {"x>0&&x<0", "x", verify.Inconsistent}, {"x>0", "0", verify.Failed},
	} {
		src := `fn f(x:i64)->i64 requires{` + tc.pre + `} ensures(r){r>0}{` + tc.expr + `}`
		got := verify.Assess(t.Context(), engine.AnalyzeTypes("a.mk", src), verify.Options{Function: "f"})
		if got.Status != tc.want {
			t.Error(tc, got)
		}
		if got.Status == verify.Failed && got.Counterexample == "" {
			t.Fatal("missing witness")
		}
	}
}
