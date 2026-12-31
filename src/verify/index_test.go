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

func TestDynamicTupleAndNestedLookupZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source, run string
		want              verify.Status
		runtimeError      bool
	}{
		{"tuple static absent", "fn f(){(1,true)[4]==none() && (1,true)[-3]==none()}", "f()", verify.Verified, false},
		{"tuple symbolic", "fn f(i:i64){let a=(1,true); a[i]==(if i==0 || i==(-2){1}else{if i==1 || i==(-1){true}else{none()}})}", "f(-1)", verify.Verified, false},
		{"tuple dynamic false", "fn f(i:i64){(1,2)[i]!=none()}", "f(2)", verify.Failed, false},
		{"tuple get dynamic", "fn f(i:i64){let a=(1,true); a.get(i).isSome()==(i>=(-2) && i<2)}", "f(-2)", verify.Verified, false},
		{"tuple get literal", "fn f(){let a=(1,true); a.get(-1).unwrapOr(false) && !a.get(2).isSome()}", "f()", verify.Verified, false},
		{"tuple stored None", "fn f(){let a=(none(),1); a.get(0).isSome() && a[0]==none() && !a.get(2).isSome()}", "f()", verify.Verified, false},
		{"jagged symbolic", "fn f(i:i64){let a=[[1,2],[3]]; a[i,1]==(if i==0||i==(-2){2}else{none()})}", "f(-2)", verify.Verified, false},
		{"nested map array", "fn f(k:i64){let a={1:[4,5]}; a[k,-1]==(if k==1{5}else{none()})}", "f(1)", verify.Verified, false},
		{"nested array matrix", "fn f(){let a=[[1,2;3,4],[5,6;7,8]]; a[-1,0,-1]==6 && a[2,0,0]==none()}", "f()", verify.Verified, false},
		{"missing array skips division", "fn f(){let a=[[1]]; a[2,1/0]==none()}", "f()", verify.Verified, false},
		{"present array evaluates division", "fn f(){let a=[[1]]; a[0,1/0]==none()}", "f()", verify.Failed, true},
		{"missing map skips division", "fn f(){let a={1:[1]}; a[2,1/0]==none()}", "f()", verify.Verified, false},
		{"missing matrix row skips column", "fn f(){let a=[[1,2;]]; a[0,1,1/0]==none()}", "f()", verify.Verified, false},
		{"nested tuple constant", "fn f(){let a=([1],true); a[0,0]==1 && a[3,1/0]==none()}", "f()", verify.Verified, false},
		{"nested stored option", "fn f(){let a:Array<Array<Option<i64>>>=[[none(),some(1)]]; a[0,0]==none() && a[0,1]==some(1) && a[1,1]==none()}", "f()", verify.Verified, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := engine.NewSession(engine.Options{Typed: true}).Execute("index.mk", tc.source+"; "+tc.run)
			if tc.runtimeError {
				if len(rt.Diagnostics) == 0 {
					t.Fatal("expected runtime diagnostic")
				}
			} else {
				want := "true"
				if tc.want == verify.Failed {
					want = "false"
				}
				if len(rt.Diagnostics) != 0 || rt.Value == nil || rt.Value.Inspect() != want {
					t.Fatalf("runtime: %+v; want %s", rt, want)
				}
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", got, err, tc.want, q.Script())
			}
		})
	}
}
