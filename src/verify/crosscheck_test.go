package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/verify/crosscheck"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Exercise the actual Build/Solve pair under the existing Z3 CI gate.
func TestZ3CrossCheck(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		status       verify.Status
		count        int
	}{
		{"contract", `fn f(balance:u8, amount:u8)->u8
			requires { amount <= balance }
			ensures(r) { r + amount == balance }
			{ balance - amount }`, verify.Verified, 65536},
		{"overflow", "fn f(x:i8,b:Bool){if(b){-x}else{x}}", verify.Failed, 512},
		{"corrupt", "fn f(x:u8){x+1}", verify.Verified, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := verify.Options{Function: "f"}
			checked := engine.AnalyzeTypes("crosscheck.mk", tc.source)
			q, err := verify.Build(checked, opts)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "corrupt" {
				// Z3 answers UNSAT correctly for the wrong translation.
				q.SMTLIB = strings.Replace(q.SMTLIB, "(+ p0 1)", "(+ p0 0)", 1)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.status {
				t.Fatal(r, err)
			}
			n, err := crosscheck.Check(ctx, checked, opts, q, r)
			if tc.name == "corrupt" {
				if n != 0 || err == nil || !strings.Contains(err.Error(), "translation mismatch at ((p0 255))") {
					t.Fatal(n, err)
				}
				t.Log(err)
				return
			}
			if err != nil || n != tc.count {
				t.Fatal(n, r, err)
			}
			t.Logf("Z3 %s, %d assignments, witness: %s", r.Status, n, r.Counterexample)
		})
	}
}
