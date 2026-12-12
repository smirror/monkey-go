package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestZ3DefinedScalarIdentity(t *testing.T){
	if _,err:=exec.LookPath("z3");err!=nil{
		if os.Getenv("MONKEY_REQUIRE_Z3")=="1"{t.Fatal(err)}
		t.Skip("optional z3 executable not installed")
	}
	for _,tc:=range []struct{source string; prove bool; want verify.Status}{
		{`type Score=u8; fn f(x:Score){x-x==0}`,true,verify.Verified},
		{`type Score=u8; fn f(x:Score){x+1}`,false,verify.Failed},
		{`type Score=i64; fn f(x:Score){-x}`,false,verify.Failed},
		{`type Score=u8; type Verified=Score; fn f(x:Verified){Verified(Score(x))==x}`,true,verify.Verified},
		{`type Flag=Bool; fn f(x:Flag){Bool(x)==Bool(x)}`,true,verify.Verified},
		{`type A=i64; type B=i64; fn f(){[A(1)]!=[B(1)]}`,true,verify.Verified},
		{`type Score=i64; fn f(){Score(-5)%2 == -1}`,true,verify.Verified},
	}{
		t.Run(tc.source,func(t *testing.T){
			q:=build(t,tc.source,verify.Options{Function:"f",Prove:tc.prove})
			ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
			r,err:=verify.Solve(ctx,q);if err!=nil||r.Status!=tc.want{t.Fatalf("got %+v %v; want %s\n%s",r,err,tc.want,q.Script())}
		})
	}
}
