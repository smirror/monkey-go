package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestSequenceVerificationZ3(t *testing.T) {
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
		{"array input length", "fn f(a:Array<i64>){a.len()>=0}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"array coordinate vector", "fn f(){[42].get([0]).unwrapOr(0)==42}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"matrix coordinate vector", "fn f(){[1,2;3,4].get([1,0]).unwrapOr(0)==3}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"dynamic coordinate vector", "fn f(){let coords=[0]; [1;2].get(coords)==none()}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"array shape", "fn f(a:Array<i64>){a.shape()==[a.len()]}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"matrix shape is not transposed", "fn f(){[1,2;].shape()==[2,1]}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"array input domain", "fn f(a:Array<u8>){match a.get(0){Option.None=>true,Option.Some(x)=>x<=255}}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"push nonmutation", "fn f(x:i64){let a=[x]; let b=a.push(2); a.len()==1 && b.len()==2 && b.get(-1).unwrapOr(0)==2}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"negative raw index", "fn f(){let a=[1,2]; a[-1]==2 && a[-3]==none()}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"raw match", "fn f(i:i64){let a=[1,2]; match a[i]{Option.None=>true,x=>x>0}}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"refinement", "fn f(i:i64){let v=[1,2][i]; if v!=none(){v>0}else{true}}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"absence not error", "fn f(i:i64){[1].get(i).unwrapOr(0)>=0}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"false property", "fn f(i:i64){[1].get(i).isSome()}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"matrix read", "fn f(){let m=[1,2;3,4]; m.shape()==[2,2] && m.get(-1,-1).unwrapOr(0)==4 && m[2,0]==none()}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"matrix missing row skips col", "fn f(){[1,2;][1,1/0]==none()}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"get eager col", "fn f(){[1,2;].get(1,1/0).isSome()}", verify.Options{Function: "f"}, verify.Failed},
		{"option eager fallback", "fn f(){some(1).unwrapOr(1/0)}", verify.Options{Function: "f"}, verify.Failed},
		{"empty", "fn f(){let a:Array<i64>=[]; a.rest().len()==0 && a.first()==none()}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"array signed zeros", "fn f(){let a:Array<f32>=[0.0]; let b:Array<f32>=[-0.0]; a==b}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"array input contract", "fn f(a:Array<i64>)->Array<i64>{a}; fn post(a:Array<i64>,result:Array<i64>){a==result}", verify.Options{Function: "f", Ensures: "post"}, verify.Verified},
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
