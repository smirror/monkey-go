package verify_test

import(
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)
var guardProofCases=[]struct{name,source string;want verify.Status}{
	{"nonzero","fn f(x:i64){match x{n if n!=0=>n/n==1,_=>true}}",verify.Verified},
	{"false guard falls through","fn f(x:i64){match x{n if n<0=>true,n if n>=0=>true,_=>false}}",verify.Verified},
	{"unmatched guard not evaluated","fn f(){match false{true if 1/0>0=>false,_=>true}}",verify.Verified},
	{"matched guard fault","fn f(){match true{true if 1/0>0=>true,_=>true}}",verify.Failed},
	{"false guard skips body","fn f(){match 1{_ if false=>1/0==0,_=>true}}",verify.Verified},
	{"counterexample","fn f(x:i64){match x{n if n>0=>n>1,_=>true}}",verify.Failed},
	{"nominal binder","struct P{x:i64};fn f(p:P){match p{P{x:n} if n!=0=>n/n==1,P{}=>true}}",verify.Verified},
}
func TestGuardProofBuild(t *testing.T){
	for _,tc:=range guardProofCases{t.Run(tc.name,func(t *testing.T){build(t,tc.source,verify.Options{Function:"f",Prove:true})})}
}
func TestGuardProofZ3(t *testing.T){
	if _,err:=exec.LookPath("z3");err!=nil{
		if os.Getenv("MONKEY_REQUIRE_Z3")=="1"{t.Fatal(err)}
		t.Skip("optional z3 executable not installed")
	}
	for _,tc:=range guardProofCases{
		t.Run(tc.name,func(t *testing.T){
			q:=build(t,tc.source,verify.Options{Function:"f",Prove:true})
			ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
			got,err:=verify.Solve(ctx,q)
			if err!=nil||got.Status!=tc.want{t.Fatalf("got %+v %v want %s",got,err,tc.want)}
		})
	}
}
func TestGuardEffectsRejectedByVerifier(t *testing.T){
	source:="fn f(){let mut n=0;match 1{_ if (n+=1)==1=>true,_=>false}}"
	r:=engine.AnalyzeTypes("guard.mk",source)
	if len(r.Diagnostics)!=0{t.Fatal(r.Diagnostics)}
	if _,err:=verify.Build(r,verify.Options{Function:"f",Prove:true,MaxLoopIterations:3});err==nil{
		t.Fatal("verifier accepted stateful guard")
	}
}
