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

const recursiveCountdown = `
fn allowed(n:u8) { n <= 3 }
fn countdown(n:u8)->u8 { if n==0 {0} else {countdown(n-1)} }
fn zero(n:u8, result:u8) { result==0 }
`

func TestBoundedRecursionOptions(t *testing.T) {
	r := engine.AnalyzeTypes("recursive.mk", recursiveCountdown)
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	for _, depth := range []int{-1, 0, 33} {
		if _, err := verify.Build(r, verify.Options{Function: "countdown", MaxRecursionDepth: depth}); err == nil {
			t.Fatalf("accepted depth %d", depth)
		}
	}
	build(t, recursiveCountdown, verify.Options{Function: "countdown", Requires: "allowed", Ensures: "zero", MaxRecursionDepth: 4})
}

func TestBoundedRecursionZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		options      verify.Options
		want         verify.Status
	}{
		{"terminates", recursiveCountdown, verify.Options{Function: "countdown", Requires: "allowed", Ensures: "zero", MaxRecursionDepth: 4}, verify.Verified},
		{"cutoff", recursiveCountdown, verify.Options{Function: "countdown", Requires: "allowed", Ensures: "zero", MaxRecursionDepth: 3}, verify.Failed},
		{"no precondition", recursiveCountdown, verify.Options{Function: "countdown", MaxRecursionDepth: 4}, verify.Failed},
		{"nonterminating", "fn f(x:i64)->i64{f(x)}", verify.Options{Function: "f", MaxRecursionDepth: 2}, verify.Failed},
		{"dead recursion", "fn f(x:Bool)->Bool{if x {true} else {f(x)}}; fn pre(x:Bool){x}", verify.Options{Function: "f", Requires: "pre", Prove: true, MaxRecursionDepth: 1}, verify.Verified},
		{"unsafe before call", "fn f(x:u8)->u8{if x==0 {0} else {f(x+255)}}", verify.Options{Function: "f", MaxRecursionDepth: 2}, verify.Failed},
		{"float result", "fn f(x:Bool)->f32{if x {1.0} else {f(true)}}", verify.Options{Function: "f", MaxRecursionDepth: 2}, verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, tc.options)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v, %v; want %s", r, err, tc.want)
			}
		})
	}
}
