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

func TestZ3DefinedCompositeAndFloat(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		source string
		prove  bool
		want   verify.Status
	}{
		{`type Money f64;fn f(){let x:Money=-2; x+1 == -1}`, true, verify.Verified},
		{`type Small f32;fn f(){let a:Small=0.0;let b:Small=-0.0;[a]==[b]}`, true, verify.Verified},
		{`type Small f32;fn f(x:Small){x/0.0}`, false, verify.Failed},
		{`type Small f32;fn f(x:Small){-x==x}`, true, verify.Failed},
		{`type Small f32;fn f(x:Small){Small(f32(x))==x}`, true, verify.Verified},
		{`type Score i64;fn f(x:Score){int(x)==i64(x)}`, true, verify.Verified},
		{`type Scores Array<i64>;fn f(x:Scores){Scores(underlying(x))==x}`, true, verify.Verified},
		{`type A Array<i64>;type B Array<i64>;fn f(){[A([1])]!=[B([1])]}`, true, verify.Verified},
		{`struct P{x:u8};type Wrapped P;fn f(x:Wrapped){P(x).x<=255}`, true, verify.Verified},
		{`type Wrapped Option<i64>;fn f(){underlying(Wrapped(none()))==none()}`, true, verify.Verified},
		{`type A i64;type B i64;fn f(){ {A(1):42}!={B(1):42} }`, true, verify.Verified},
		{`type Key u8;fn f(){let h:HashMap<Key,i64>={1:42,1:43}; h.get(1).unwrapOr(0)==43}`, true, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: tc.prove})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", r, err, tc.want, q.Script())
			}
		})
	}
}

func TestDefinedUnsupportedPayloadFailsClosed(t *testing.T) {
	for _, source := range []string{
		`type Name String;fn f(x:Name){i64(string(x))==1}`,
		`type Job fn(i64)->i64;fn f(x:Job){underlying(x)(0)==0}`,
		`struct Tree{children:HashMap<String,Tree>};type Wrapped Tree;fn f(x:Wrapped){x==x}`,
	} {
		checked := engine.AnalyzeTypes("unsupported.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.Build(checked, verify.Options{Function: "f", Prove: true}); err == nil {
			t.Fatal("unsupported payload accepted", source)
		}
	}
}
