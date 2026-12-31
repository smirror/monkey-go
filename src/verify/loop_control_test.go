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

func TestBoundedLoopControlZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source, run string
		bound             int
		want              verify.Status
		runtime           string
	}{
		{"while break", "fn f(){let mut n=0; while true{n+=1; if n==2{break}; n+=0}; n==2}", "f()", 2, verify.Verified, "true"},
		{"range break avoids cutoff", "fn f(){let mut n=0; for i in range(100){n+=1; break}; n==1}", "f()", 1, verify.Verified, "true"},
		{"array break avoids cutoff", "fn f(){let mut n=0; for x in [1,2,3,4]{n+=x; break}; n==1}", "f()", 1, verify.Verified, "true"},
		{"tuple iteration", "fn f(){let mut n=0; for (a,b) in [(1,2),(3,4)] {n+=a+b}; n==10}", "f()", 2, verify.Verified, "true"},
		{"record iteration", "struct P{x:i64,y:i64}; fn f(){let mut n=0; for P{x,y} in [P{x:2,y:3},P{x:4,y:5}] {if x==2{continue}; n+=x+y}; n==9}", "f()", 2, verify.Verified, "true"},
		{"continue does not terminate", "fn f(){let mut n=0; for i in range(4){if i==1{continue}; n+=i}; n==5}", "f()", 4, verify.Verified, "true"},
		{"while continue", "fn f(){let mut n=0; let mut s=0; while n<3{n+=1; if n==2{continue}; s+=n}; s==4}", "f()", 3, verify.Verified, "true"},
		{"guarded error after continue", "fn f(){let mut n=0; for i in range(3){if i==0{continue}; n+=6/i}; n==9}", "f()", 3, verify.Verified, "true"},
		{"guarded error after break", "fn f(){let mut n=0; for i in range(3){if i==0{break}; n+=1/0}; n==0}", "f()", 1, verify.Verified, "true"},
		{"nested loop consumes signal", "fn f(){let mut n=0; for i in range(3){for j in range(4){n+=1; break}; n+=2}; n==9}", "f()", 3, verify.Verified, "true"},
		{"nested conditional", "fn f(c:Bool){let mut n=0; for i in range(3){if c{if i==1{break}}else{if i==0{continue}}; n+=1}; n==(if c{1}else{2})}", "f(true)", 3, verify.Verified, "true"},
		{"value before exit", "fn f(){let mut n=0; for i in range(3){n=i; if i==1{break}; n=9}; n==1}", "f()", 2, verify.Verified, "true"},
		{"fresh locals and continue", "fn f(){let mut n=0; for i in range(3){if i==1{continue}; let mut a=i; a=i+1; n=a}; n==3}", "f()", 3, verify.Verified, "true"},
		{"array snapshot on continue", "fn f(){let mut a=[1,2,3]; let mut n=0; for x in a{if x==2{a=[9]; continue}; n+=x}; n==4 && a==[9]}", "f()", 3, verify.Verified, "true"},
		{"continue still owes cutoff", "fn f(){for i in range(4){continue}; true}", "f()", 3, verify.Failed, "true"},
		{"false property", "fn f(){let mut n=0; for i in range(3){n+=1; break}; n==3}", "f()", 1, verify.Failed, "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := engine.NewSession(engine.Options{Typed: true}).Execute("control.mk", tc.source+"; "+tc.run)
			if len(rt.Diagnostics) != 0 || rt.Value == nil || rt.Value.Inspect() != tc.runtime {
				t.Fatalf("runtime: %+v; want %s", rt, tc.runtime)
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: tc.bound})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := verify.Solve(ctx, q)
			if err != nil || got.Status != tc.want {
				t.Fatalf("got %+v %v; want %s\n%s", got, err, tc.want, q.Script())
			}
		})
	}
}
