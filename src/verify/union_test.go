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

func TestClosedUnionVerification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source, run string
		want              verify.Status
		value             string
	}{
		{"heterogeneous array", "fn f(){let a=[1,true,2]; a[1]==true && a[0]==1 && a[3]==none()}", "f()", verify.Verified, "true"},
		{"union symbolic match", "fn f(x:i64|Bool){match x{true=>true,false=>true,n=>n==n}}", "f(42)", verify.Verified, "true"},
		{"three members", "fn f(x:i64|Bool|None){match x{Option.None=>true,true=>true,false=>true,n=>n==n}}", "f(none())", verify.Verified, "true"},
		{"union literal counterexample", "fn f(x:i64|Bool){match x{true=>true,false=>true,n=>n>0}}", "f(-1)", verify.Failed, "false"},
		{"narrowed raw access", "fn f(i:i64){let x=[1,true][i]; if x==none(){true}else{x!=none()}}", "f(5)", verify.Verified, "true"},
		{"cross width numeric", "fn f(){let a:u8=42; let b:i64=42; let x:u8|i64=a; let y:u8|i64=b; x==y}", "f()", verify.Verified, "true"},
		{"cross width float", "fn f(){let a:f32=1.0; let x:f32|i64=a; let y:f32|i64=1; x==y}", "f()", verify.Verified, "true"},
		{"none representation", "fn f(){let a:Option<i64>=none(); let x:Option<i64>|None=a; x==none()}", "f()", verify.Verified, "true"},
		{"nested option match", "fn f(x:Option<i64>|Bool){match x{Option.None=>true,Option.Some(n)=>n==n,true=>true,false=>true}}", "f(some(42))", verify.Verified, "true"},
		{"nested union binder", "fn f(x:Option<i64>|Option<Bool>){match x{Option.None=>true,Option.Some(n)=>n==n}}", "f(some(true))", verify.Verified, "true"},
		{"stored none", "fn f(){let a:Array<Option<i64>>=[none()]; let x=a[0]; x==none() && a.get(0).isSome() && !a.get(1).isSome()}", "f()", verify.Verified, "true"},
		{"semantic array equality", "fn f(){let a:u8=42; let b:i64=42; let x:Array<u8|i64>=[a]; let y:Array<u8|i64>=[b]; x==y}", "f()", verify.Verified, "true"},
		{"different array descriptors", "fn f(){let a:Array<u8>=[42]; let b:Array<i64>=[42]; a==b}", "f()", verify.Verified, "true"},
		{"map payload union", "fn f(){let a:HashMap<i64,i64|Bool>={1:true}; a[1]==true && a[2]==none()}", "f()", verify.Verified, "true"},
		{"result error payload union", "fn f(x:Result<i64,i64|Bool>){match x{Result.Ok(n)=>n==n,Result.Err(e)=>e==e}}", "f(err(true))", verify.Verified, "true"},
		{"generic specialization", "fn id<T>(x:T)->T{x}; fn f(x:i64|Bool){id(x)==x}", "f(true)", verify.Verified, "true"},
		{"nominal tag", "struct A{x:i64}; struct B{x:i64}; fn f(){let a:A|B=A{x:1}; let b:A|B=B{x:1}; a!=b}", "f()", verify.Verified, "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := engine.NewSession(engine.Options{Typed: true}).Execute("union.mk", tc.source+"; "+tc.run)
			if len(r.Diagnostics) != 0 || r.Value == nil || r.Value.Inspect() != tc.value {
				t.Fatalf("interpreter: %+v", r)
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", got, err, tc.want, q.Script())
			}
		})
	}
}
