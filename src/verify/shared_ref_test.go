package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Fix the Boolean input independently in each run; require actual
// interpreter behavior and solver result to agree, including failure paths.
func TestLocalValueBranchEffectsZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		want         verify.Status
		overflow     bool
	}{
		{"branch local state", "fn f(c:Bool){let mut n=0; if c {n=1} else {n=2}; n==(if c {1}else{2})}", verify.Verified, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, arg := range []string{"true", "false"} {
				actual := engine.NewSession(engine.Options{Typed: true}).Execute("shared.mk", tc.source+"; f("+arg+")")
				if tc.overflow {
					if len(actual.Diagnostics) == 0 {
						t.Fatal("expected runtime overflow")
					}
				} else {
					want := "true"
					if tc.want == verify.Failed {
						want = "false"
					}
					if len(actual.Diagnostics) != 0 || actual.Value == nil || actual.Value.Inspect() != want {
						t.Fatalf("interpreter: %+v; want %s", actual, want)
					}
				}
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("SMT: %+v, %v; want %s\n%s", r, err, tc.want, q.Script())
			}
		})
	}
}
