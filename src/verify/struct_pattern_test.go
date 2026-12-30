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

var structPatternCases = []struct {
	name, source string
	want         verify.Status
}{
	{"named order", "struct P{x:i64,y:Bool};fn f(p:P){match p{P{y:b,x:n}=>n==p.x && b==p.y}}", verify.Verified},
	{"omit fields", "struct P{x:i64,y:Bool};fn f(p:P){match p{P{}=>true}}", verify.Verified},
	{"nested tag", "struct P{x:Option<u8>,y:i64};fn f(p:P){match p{P{x:Some(n)}=>n<=255,P{x:None}=>true}}", verify.Verified},
	{"distinct nominal union", "struct A{x:i64};struct B{x:i64};fn f(p:A|B){match p{A{x:n}=>n==n,B{x:n}=>n==n}}", verify.Verified},
	{"destructure", "struct P{x:i64,y:Bool};fn f(p:P){let P{y:b,x:n}=p;n==p.x && b==p.y}", verify.Verified},
	{"nested destructure", "struct P{x:i64};struct Outer{p:P};fn f(v:Outer){let Outer{p:P{x:n}}=v;n==v.p.x}", verify.Verified},
	{"generic", "struct Box<T>{value:T};fn same<T>(b:Box<T>)->Bool{match b{Box<T>{value:x}=>x==b.value}};fn f(b:Box<i64>){same(b)}", verify.Verified},
	{"counterexample", "struct P{x:u8};fn f(p:P){match p{P{x:n}=>n<255}}", verify.Failed},
	{"nonselected fault", "struct P{x:Bool};fn f(){match (P{x:true}){P{x:true}=>1,P{x:false}=>1/0}}", verify.Verified},
}

func TestStructPatternQueryConstruction(t *testing.T) {
	for _, tc := range structPatternCases {
		t.Run(tc.name, func(t *testing.T) {
			opts := verify.Options{Function: "f", Prove: tc.name != "nonselected fault"}
			q := build(t, tc.source, opts)
			if !strings.Contains(q.Script(), "(check-sat)") {
				t.Fatal("missing query")
			}
		})
	}
}

func TestStructPatternZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range structPatternCases {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: tc.name != "nonselected fault"})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("got %+v %v want %s", got, err, tc.want)
			}
		})
	}
}

func TestMutableStructDestructureVerificationBoundary(t *testing.T) {
	r := engine.AnalyzeTypes("verify.mk", "struct P{x:i64};fn f(p:P){let mut P{x}=p;x+=1;x}")
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	if _, err := verify.Build(r, verify.Options{Function: "f"}); err == nil {
		t.Fatal("unsupported mutable destructure accepted")
	}
}
