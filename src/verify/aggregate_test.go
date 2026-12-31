package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAggregateZ3(t *testing.T) {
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
		{"record input range", "struct P { x:u8, y:i8 }; fn f(p:P){p.x<=255 && p.y>=-128}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"record overflow", "struct P { x:u8 }; fn f(p:P){p.x+1}", verify.Options{Function: "f"}, verify.Failed},
		{"record round trip", "struct P {x:i64,y:Bool}; fn f(p:P){P { y:p.y,x:p.x }==p}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"aggregate contract", "struct P {x:i64}; fn f(p:P)->P{P{x:p.x}}; fn post(p:P,r:P){p==r}", verify.Options{Function: "f", Ensures: "post"}, verify.Verified},
		{"tuple index", "fn f(x:i64,y:Bool){let p=(x,y); p[0]==x && p[-1]==y}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"enum input", "enum E {Empty,Value(u8)}; fn f(e:E){match e { E.Empty=>{true}, E.Value(x)=>{x<=255} }}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"enum construction", "enum E {A,B(i64)}; fn f(x:i64){E.B(x)!=E.A}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"enum payload counterexample", "enum E {A,B(u8)}; fn f(e:E){match e { E.A=>{true}, E.B(x)=>{x<255} }}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"nested fp signed zero", "struct P{x:f32}; fn f(){let a=P{x:0.0}; let b=P{x:-0.0}; (a,true)==(b,true)}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"nested tuple pattern", "fn f(x:i64){match (x,true) { (y,_)=>{y==x} }}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"unreachable branch safety", "enum E {A,B}; fn f(){match E.A {E.A=>{1}, E.B=>{1/0}}}", verify.Options{Function: "f"}, verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, tc.options)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			result, err := verify.Solve(ctx, q)
			if err != nil || result.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", result, err, tc.want, q.Script())
			}
		})
	}
}
