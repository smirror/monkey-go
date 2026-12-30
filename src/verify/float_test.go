package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestFloatingQueryPreservesWidth(t *testing.T) {
	for _, tc := range []struct{ source, width, bits string }{
		{"fn f(x:f32)->f32{x+0.1}", "(_ FloatingPoint 8 24)", "#x3dcccccd"},
		{"fn f(x:f64)->f64{x+0.1}", "(_ FloatingPoint 11 53)", "#x3fb999999999999a"},
	} {
		q := build(t, tc.source, verify.Options{Function: "f"})
		for _, want := range []string{"(set-logic ALL)", tc.width, tc.bits, "fp.add RNE", "fp.isNaN", "fp.isInfinite"} {
			if !strings.Contains(q.Script(), want) {
				t.Fatalf("missing %s: %s", want, q.Script())
			}
		}
	}
}

func TestZ3FloatingVerification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source, runtime string
		options               verify.Options
		want                  verify.Status
		value, errorText      string
	}{
		{"finite-reflexivity", `fn f(x:f64){x==x}`, `f(-0.0)`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"signed-zero", `fn f(){-0.0==0.0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"division-zero", `fn f()->f64{1.0 / -0.0}`, `f()`, verify.Options{Function: "f"}, verify.Failed, "", "division by zero"},
		{"short-circuit", `fn f(){true || 1.0/0.0==1.0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"f32-rounding", `fn f(){let x:f32=16777216; (x+1)-x==0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"f64-rounding", `fn f(){let x:f64=9007199254740992; (x+1)-x==0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"f32-overflow", `fn f()->f32{let x:f32=340282346638528859811704183484516925440.0; x+x}`, `f()`, verify.Options{Function: "f"}, verify.Failed, "", "non-finite"},
		{"guarded-contract", `fn pre(x:f32){x==2.0}; fn f(x:f32){x*x}; fn post(x:f32,r:f32){r==4.0}`, `let x:f32=2.0; f(x)`, verify.Options{Function: "f", Requires: "pre", Ensures: "post"}, verify.Verified, "4.0", ""},
		{"exact-mixed-floats", `fn f(){let a:f32=0.1; a!=0.1}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"exact-int-float", `fn f(){9007199254740993!=9007199254740992.0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"default-width-promotion", `fn f(){let n:i64=9007199254740993; n+0.0==9007199254740992.0}`, `f()`, verify.Options{Function: "f", Prove: true}, verify.Verified, "true", ""},
		{"false-property", `fn f(x:f32){x>0.0}`, `let x:f32=-1.0; f(x)`, verify.Options{Function: "f", Prove: true}, verify.Failed, "false", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime := engine.NewSession(engine.Options{Typed: true}).Execute("float.mk", tc.source+"; "+tc.runtime)
			if tc.errorText != "" {
				if len(runtime.Diagnostics) == 0 || !strings.Contains(runtime.Diagnostics[0].Message, tc.errorText) {
					t.Fatalf("interpreter: %+v", runtime)
				}
			} else if len(runtime.Diagnostics) != 0 || runtime.Value == nil || runtime.Value.Inspect() != tc.value {
				t.Fatalf("interpreter: %+v", runtime)
			}
			q := build(t, tc.source, tc.options)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("SMT: %+v %v; want %s\n%s", got, err, tc.want, q.Script())
			}
		})
	}
}
