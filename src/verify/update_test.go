package verify_test

import (
	"context"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAggregateUpdatesAndArrayIteration(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		want         verify.Status
	}{
		{"array snapshot", "fn f(){let mut a=[1,2]; let old=a; a[-1]=9; a.get(1).unwrapOr(0)==9 && old.get(1).unwrapOr(0)==2}", verify.Verified},
		{"nested", "fn f(){let mut a=[[1,2],[3,4]]; a[0,1]=7; a==[[1,7],[3,4]]}", verify.Verified},
		{"matrix", "fn f(){let mut m=[1,2;3,4]; let old=m; m[-1,0]=9; m==[1,2;9,4] && old==[1,2;3,4]}", verify.Verified},
		{"record", "struct R{a:Array<i64>}; fn f(){let mut r=R{a:[1,2]}; let old=r; r.a[1]+=3; r.a==[1,5] && old.a==[1,2]}", verify.Verified},
		{"out of range", "fn f(){let mut a=[1]; a[1]=2; true}", verify.Failed},
		{"update overflow", "fn f(x:u8){let mut a=[x]; a[0]+=1; true}", verify.Failed},
		{"rebinding", "fn f(){let mut a=[1]; let old=a; a=[2]; a==[2] && old==[1]}", verify.Verified},
		{"array loop", "fn f(){let mut total=0; for x in [1,2,3]{total+=x}; total==6}", verify.Verified},
		{"array loop snapshot", "fn f(){let mut a=[1,2,3]; let mut total=0; for x in a{total+=x; a=[9]}; total==6 && a==[9]}", verify.Verified},
		{"array loop cutoff", "fn f(){let mut total=0; for x in [1,2,3,4]{total+=x}; true}", verify.Failed},
		{"loop updates", "fn f(){let mut a=[1,2,3]; for i in range(3){a[i]+=2}; a==[3,4,5]}", verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v, %v; want %s\n%s", r, err, tc.want, q.Script())
			}
		})
	}
}
