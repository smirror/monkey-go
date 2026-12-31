package synthesis

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"monkey-go/src/verify"
)

const same = `fn f(x:i64)->i64 ensures(r){r==x}{?body}`

func proveOne(t *testing.T, src, term string, budget time.Duration) Trial {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	trials, err := Prove(ctx, Request{Filename: "test.mk", Source: src, Function: "f", Expressions: []string{term}, PerCandidate: budget})
	if err != nil || len(trials) != 1 {
		t.Fatalf("%s: %v, %v", src, trials, err)
	}
	return trials[0]
}
func TestTrialSemantics(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("requires z3")
	}
	for _, tc := range []struct {
		src, term string
		want      verify.Status
	}{
		{same, "x", verify.Verified},
		{same, "x+1", verify.Failed},
		{`fn f(x:i64)->i64 requires{x>0 && x<0} ensures(r){r==x}{?body}`, "x+1", verify.Inconsistent},
		{`fn f(x:i64)->i64 requires{x>0} ensures(r){r==x}{?body}`, "x", verify.Verified},
		{`fn f(x:i64)->i64 requires{x>0} ensures(r){r==x}{?body}`, "0", verify.Failed},
	} {
		got := proveOne(t, tc.src, tc.term, time.Second*3)
		if got.Status != tc.want {
			t.Errorf("%s %s: %+v", tc.src, tc.term, got)
		}
	}
}
func TestRejectedTrials(t *testing.T) {
	for _, term := range []string{"true", "x; x", "?again", "x);print(1);(x", "missing", "", "let a=1", strings.Repeat(" ", 4096) + "x"} {
		if got := proveOne(t, same, term, time.Second); got.Status != verify.Unsupported {
			t.Errorf("%s: %+v", term, got)
		}
	}
	if got := proveOne(t, `fn f(x:i64)->i64{?body}`, "x", time.Second); got.Status != verify.NoContract {
		t.Fatal(got)
	}
	if got := proveOne(t, same, "x", time.Nanosecond); got.Status != verify.Timeout {
		t.Fatal(got)
	}
}
func TestBatchLimits(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	r := Request{Filename: "test.mk", Source: same, Function: "f", PerCandidate: time.Second}
	if _, err := Prove(context.Background(), r); err == nil {
		t.Error("no shared deadline")
	}
	r.Expressions = make([]string, 33)
	if _, err := Prove(ctx, r); err == nil {
		t.Error("too many expressions")
	}
	r.Expressions = nil
	for _, src := range []string{
		`fn f(){1}`, `fn f()->i64{?a+?b}`, `fn other()->i64{?x};fn f(){1}`,
		`let f=1;fn other()->i64{?x}`, `let bad:Bool=1;` + same,
	} {
		r.Source = src
		if _, err := Prove(ctx, r); err == nil {
			t.Errorf("accepted %s", src)
		}
	}
	cancel()
	r.Source = same
	if _, err := Prove(ctx, r); err == nil {
		t.Fatal("canceled batch")
	}
}

func TestProofTargetUsesVisibleDeclaration(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	const identity = `fn f(y:i64)->i64 ensures(z){z==y}{y}`
	r := Request{Filename: "test.mk", Source: same + ";" + identity, Function: "f", Expressions: []string{"0"}, PerCandidate: time.Second}
	if trials, err := Prove(ctx, r); err == nil || len(trials) != 0 {
		t.Fatalf("verified another declaration: %v, %v", trials, err)
	}
	r.Source = identity + ";" + same
	h, _, err := r.prepare(ctx)
	if err != nil || h.Name != "body" {
		t.Fatal(h, err)
	}
}

func TestGeneratedCandidatesHaveIndependentTimeouts(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req := Request{Filename: "test.mk", Source: same, Function: "f", PerCandidate: time.Nanosecond}
	trials, err := Prove(ctx, req)
	want := []string{"x", "x + x", "x - x", "x * x"}
	if err != nil || len(trials) != len(want) {
		t.Fatalf("trials=%+v err=%v", trials, err)
	}
	for i, trial := range trials {
		if trial.Expression != want[i] {
			t.Errorf("trial %d: expected %s, got %s", i, want[i], trial.Expression)
		}
		if trial.Status != verify.Timeout || trial.Detail != context.DeadlineExceeded.Error() {
			t.Errorf("trial %d: %+v", i, trial)
		}
	}
}

func TestExpiredBatchDoesNotCheckExplicitCandidates(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	req := Request{Filename: "test.mk", Source: same, Function: "f", Expressions: []string{"x"}, PerCandidate: time.Second}
	if trials, err := Prove(ctx, req); err != context.DeadlineExceeded || len(trials) != 0 {
		t.Fatalf("trials=%+v err=%v", trials, err)
	}
}
