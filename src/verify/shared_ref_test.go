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

// Fix the Boolean input independently in each run; require actual
// interpreter behavior and solver result to agree, including failure paths.
func TestSharedReferenceEffectsZ3(t *testing.T){
	if _,err:=exec.LookPath("z3");err!=nil{
		if os.Getenv("MONKEY_REQUIRE_Z3")=="1"{t.Fatal(err)}
		t.Skip("optional z3 executable not installed")
	}
	for _,tc:=range []struct{name,source string;want verify.Status;overflow bool}{
		{"shared","fn put(r:Ref[i64],x:i64){r.write(x)}; fn f(c:Bool){let r=ref(1); let alias=r; put(alias,42); r.read()==42}",verify.Verified,false},
		{"same identity","fn edit(a:Ref[i64],b:Ref[i64]){a.write(3); b.write(b.read()+1)}; fn f(c:Bool){let r=ref(1); edit(r,r); r.read()==4}",verify.Verified,false},
		{"different identities","fn edit(a:Ref[i64],b:Ref[i64]){a.write(3); b.write(b.read()+1)}; fn f(c:Bool){let a=ref(1); let b=ref(1); edit(a,b); a.read()==3 && b.read()==2}",verify.Verified,false},
		{"generic forwarding","fn put[T](r:Ref[T],v:T){r.write(v)}; fn forward(r:Ref[i64]){put(r,7)}; fn f(c:Bool){let r=ref(1); forward(r); r.read()==7}",verify.Verified,false},
		{"return snapshot","fn edit(r:Ref[i64]){let old=r.read(); r.write(9); old}; fn f(c:Bool){let r=ref(1); let old=edit(r); old==1 && r.read()==9}",verify.Verified,false},
		{"branch heap join","fn f(c:Bool){let r=ref(0); let a=r; if c {a.write(1)} else {r.write(2)}; r.read()==(if c {1}else{2})}",verify.Verified,false},
		{"one arm","fn f(c:Bool){let r=ref(1); if c {r.write(2)}; r.read()==(if c {2}else{1})}",verify.Verified,false},
		{"branch local state","fn f(c:Bool){let mut n=0; if c {n=1} else {n=2}; n==(if c {1}else{2})}",verify.Verified,false},
		{"loop call","fn inc(r:Ref[i64]){r.write(r.read()+1)}; fn f(c:Bool){let r=ref(0); for i in range(3){if c {inc(r)}}; r.read()==(if c {3}else{0})}",verify.Verified,false},
		{"while read","fn f(c:Bool){let r=ref(0); while r.read()<3 {r.write(r.read()+1)}; r.read()==3}",verify.Verified,false},
		{"local allocation isolation","fn f(c:Bool){let r=ref(1); for i in range(2){let tmp=ref(i); if c {tmp.write(9)}; r.write(tmp.read())}; r.read()==(if c {9}else{1})}",verify.Verified,false},
		{"dead write","fn f(c:Bool){let r=ref(1); if false {r.write(1/0)}; r.read()==1}",verify.Verified,false},
		{"false alias property","fn set(r:Ref[i64]){r.write(2)}; fn f(c:Bool){let r=ref(1); set(r); r.read()==1}",verify.Failed,false},
		{"reachable overflow","fn set(r:Ref[i8]){r.write(r.read()+1)}; fn f(c:Bool){let x:i8=127; let r=ref(x); set(r); true}",verify.Failed,true},
	}{
		t.Run(tc.name,func(t *testing.T){
			for _,arg:=range []string{"true","false"}{
				actual:=engine.NewSession(engine.Options{Typed:true}).Execute("shared.mk",tc.source+"; f("+arg+")")
				if tc.overflow {if len(actual.Diagnostics)==0{t.Fatal("expected runtime overflow")}} else {
					want:="true";if tc.want==verify.Failed{want="false"}
					if len(actual.Diagnostics)!=0 || actual.Value==nil || actual.Value.Inspect()!=want{t.Fatalf("interpreter: %+v; want %s",actual,want)}
				}
			}
			q:=build(t,tc.source,verify.Options{Function:"f",Prove:true,LocalRefEffects:true,MaxLoopIterations:3})
			ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
			r,err:=verify.Solve(ctx,q);if err!=nil || r.Status!=tc.want{t.Fatalf("SMT: %+v, %v; want %s\n%s",r,err,tc.want,q.Script())}
		})
	}
}
