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

func TestLocalReferenceEffects(t *testing.T){
	if _,err:=exec.LookPath("z3");err!=nil{
		if os.Getenv("MONKEY_REQUIRE_Z3")=="1"{t.Fatal(err)}
		t.Skip("optional z3 executable not installed")
	}
	for _,tc:=range []struct{name,source string;want verify.Status}{
		{"alias","fn f(x:i64){let r=ref(x); let a=r; a.write(42); r.read()==42 && a==r}",verify.Verified},
		{"distinct","fn f(x:i64){let a=ref(x); let b=ref(x); a.write(42); b.read()==x && a!=b}",verify.Verified},
		{"snapshot","fn f(x:i64){let r=ref(x); let before=r.read(); r.write(42); before==x}",verify.Verified},
		{"aggregate payload","fn f(x:i64){let r=ref([x]); r.write([42]); r.read().get(0).unwrapOr(0)==42}",verify.Verified},
		{"guarded read","fn f(x:i64){let r=ref(x); if x==0 {r.read()==0} else {r.read()==x}}",verify.Verified},
		{"isolated callee","fn g(x:i64){let r=ref(x); r.write(2); r.read()}; fn f(x:i64){let r=ref(x); g(x)==2 && r.read()==x}",verify.Verified},
		{"false property","fn f(){let r=ref(1); r.write(2); r.read()==1}",verify.Failed},
		{"write overflow","fn f(x:u8){let r=ref(x); r.write(x+1); r.read()==x+1}",verify.Failed},
	}{
		t.Run(tc.name,func(t *testing.T){
			q:=build(t,tc.source,verify.Options{Function:"f",Prove:true,LocalRefEffects:true})
			ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
			r,err:=verify.Solve(ctx,q);if err!=nil || r.Status!=tc.want{t.Fatalf("got %+v, %v; want %s\n%s",r,err,tc.want,q.Script())}
		})
	}
}

func TestRejectEscapingAndNestedReferenceEffects(t *testing.T){
	for _,tc:=range []struct{source string;enabled bool}{
		{"fn f(){let r=ref(1); r.read()}",false},
		{"fn f(r:Ref[i64]){r.read()}",true},
		{"fn f(){ref(1)}",true},
		{"fn f(){let r=ref(1); let a=[r]; a}",true},
		{"fn f(x:Bool){let r=ref(1); x && (if x {r.write(2); true} else {false})}",true},
		{"fn g(r:Ref[i64]){r.write(2); true}; fn f(x:Bool){let r=ref(1); x && g(r)}",true},
		{"fn g(r:Ref[i64])->Ref[i64]{r}; fn f(){let r=ref(1); let a=g(r); a.read()}",true},
		{"fn f(){let r=ref(1); print(r.read()); r.read()}",true},
	}{
		t.Run(tc.source,func(t *testing.T){
			r:=engine.AnalyzeTypes("ref.mk",tc.source);if len(r.Diagnostics)!=0{t.Fatal(r.Diagnostics)}
			if _,err:=verify.Build(r,verify.Options{Function:"f",LocalRefEffects:tc.enabled,MaxLoopIterations:2});err==nil{t.Fatal("unsupported reference effect accepted")}
		})
	}
}
