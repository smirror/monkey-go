package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestZ3DefinedScalarIdentity(t *testing.T) {
	_, solverErr := exec.LookPath("z3")
	for _, tc := range []struct {
		source string
		prove  bool
		want   verify.Status
	}{
		{`type Mask=u8; fn f(){let mut m:Mask=1;m<<=7;m|=3;m^=2;m&=0xf0;m>>=7;m==1}`, true, verify.Verified},
		{`fn f(){let mut x:i8=-65;x<<=1;x}`, false, verify.Failed},
		{`fn f(x:u8){(x&0xf0)|(x&0x0f)==x}`, true, verify.Verified},
		{`fn f(x:i8){x ^ -1 == ~x}`, true, verify.Verified},
		{`type Mask=u8;fn f(x:Mask){~~x==x}`, true, verify.Verified},
		{`fn f(){let a:i128=-1<<127; a>>127 == -1}`, true, verify.Verified},
		{`fn f(){let a:u128=1<<127; a>>127 == 1}`, true, verify.Verified},
		{`fn f(x:i8){x<<1}`, false, verify.Failed},
		{`fn f(x:u8){x>>8}`, false, verify.Failed},
		{`fn f(){1<< -1}`, false, verify.Failed},
		{`fn f(){let a:u8=128;a<<1}`, false, verify.Failed},
		{`type Score=u8; fn f(x:Score){x-x==0}`, true, verify.Verified},
		{`type Score=u8; fn f(x:Score){x+1}`, false, verify.Failed},
		{`type Score=i64; fn f(x:Score){-x}`, false, verify.Failed},
		{`type Score=u8; type Verified=Score; fn f(x:Verified){Verified(Score(x))==x}`, true, verify.Verified},
		{`type Flag=Bool; fn f(x:Flag){Bool(x)==Bool(x)}`, true, verify.Verified},
		{`type A=i64; type B=i64; fn f(){[A(1)]!=[B(1)]}`, true, verify.Verified},
		{`type Score=i64; fn f(){Score(-5)%2 == -1}`, true, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: tc.prove, MaxLoopIterations: 1})
			if solverErr != nil {
				if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
					t.Fatal(solverErr)
				}
				t.Skip("built query, optional z3 executable not installed")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", r, err, tc.want, q.Script())
			}
		})
	}
}
