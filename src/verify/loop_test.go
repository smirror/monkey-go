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

const boundedWhile = `
fn allowed(n:u8) { n<=3 }
fn f(n:u8)->u8 { let mut i=n; while i>0 { i=i-1; } i }
fn post(n:u8, result:u8) { result==0 }
`
const boundedPattern = `
fn f()->Bool {
    let mut n=0;
    while let (true,i)=(n<3,n) { n=i+1; }
    n==3
}
`
const boundedRange = `
fn allowed(n:i64) { n>=0 && n<=4 }
fn f(n:i64)->i64 { let mut sum=0; for i in range(n) { sum+=i; } sum }
fn post(n:i64, result:i64) { result==n*(n-1)/2 }
`

func TestBoundedLoopRejectsUnsupportedState(t *testing.T) {
	for _, source := range []string{
		"fn f(n:i64){let mut i=n; while i>0 {i=i-1;} i}",
		"fn f(n:i64){let mut i=n; let y=1+(if n>0 {i=0;} else {i=1;}); i}",
		"let mut global=0; fn f(n:i64){while n>0 {global=1;} n}",
		"fn f(n:i64){let x=1+(if n>0 {return n;}else{1}); x}",
		"fn f(n:i64){while false {print(n);} n}",
		"fn f(n:i64){while let Some(x)=some(n) {print(x);break;} n}",
		"fn f(n:i64){let mut i=0; while let true=((i+=1)<n) {break;} i}",
	} {
		r := engine.AnalyzeTypes("loops.mk", source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		depth := 4
		if source == "fn f(n:i64){let mut i=n; while i>0 {i=i-1;} i}" {
			depth = 0
		}
		if _, err := verify.Build(r, verify.Options{Function: "f", MaxLoopIterations: depth}); err == nil {
			t.Fatal("accepted", source)
		}
	}
}

func TestBoundedLoopsZ3(t *testing.T) {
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
		{"if let", "fn f(x:Option<i64>) {if let Some(n)=x {n==n} else {true}}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"while let", boundedPattern, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3}, verify.Verified},
		{"while let cutoff", boundedPattern, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 2}, verify.Failed},
		{"while let false", "fn f()->Bool{let mut n=0;while let false=(n>0){n+=1};n==1}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Verified},
		{"while let subject fault", "fn f(d:i64)->Bool{while let 0=1/d {break};true}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Failed},
		{"while", boundedWhile, verify.Options{Function: "f", Requires: "allowed", Ensures: "post", MaxLoopIterations: 3}, verify.Verified},
		{"while cutoff", boundedWhile, verify.Options{Function: "f", Requires: "allowed", Ensures: "post", MaxLoopIterations: 2}, verify.Failed},
		{"range", boundedRange, verify.Options{Function: "f", Requires: "allowed", Ensures: "post", MaxLoopIterations: 4}, verify.Verified},
		{"range cutoff", boundedRange, verify.Options{Function: "f", Requires: "allowed", Ensures: "post", MaxLoopIterations: 3}, verify.Failed},
		{"signed remainder assignment", "fn f()->Bool{let mut x=-17; x%=5; x == -2}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Verified},
		{"unsafe remainder assignment", "fn f(d:i64)->Bool{let mut x=17; x%=d; true}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Failed},
		{"descending", "fn f()->Bool{let mut s=0; for i in range(3,0,-1){s+=i;} s==6}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3}, verify.Verified},
		{"zero step", "fn f(step:i64){for i in range(0,0,step){} true}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Failed},
		{"empty range", "fn f()->Bool{let mut s=0; for i in range(0){s=1/0;} s==0}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Verified},
		{"range upper overflow", "fn f()->Bool{let mut s=0; for i in range(9223372036854775806,9223372036854775807,2){s+=1;} s==1}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 1}, verify.Verified},
		{"overflow in body", "fn f(x:u8)->u8{let mut n=x; for i in range(1){n=n+1;} n}", verify.Options{Function: "f", MaxLoopIterations: 1}, verify.Failed},
		{"nested", "fn f()->Bool{let mut n=0; for i in range(2){let mut j=0; while j<2{j+=1; n+=1;}} n==4}", verify.Options{Function: "f", Prove: true, MaxLoopIterations: 2}, verify.Verified},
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
