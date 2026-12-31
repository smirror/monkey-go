package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestResultVerification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{"fn f(x:i64){let r:Result<i64,Bool>=ok(x); r.isOk() && r.unwrapOr(0)==x}", verify.Verified},
		{"fn f(x:i64){let r:Result<i64,Bool>=err(true); !r.isOk() && r.errorValue().unwrapOr(false)}", verify.Verified},
		{"fn f(r:Result<u8,Bool>){match r{Result.Ok(x)=>x<=255,Result.Err(_)=>true}}", verify.Verified},
		{"fn f(r:Result<i64,Bool>){if r.isOk(){r.unwrapOr(0)==r.unwrapOr(1)}else{true}}", verify.Verified},
		{"fn f(){let r:Result<i64,Bool>=ok(42); r.unwrapOr(1/0)==42}", verify.Failed},
		{"fn f(){let r:Result<i64,Bool>=err(false); r.isOk()}", verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			v, err := verify.Solve(ctx, q)
			if err != nil || v.Status != tc.want {
				t.Fatalf("%+v %v want %s", v, err, tc.want)
			}
		})
	}
}
