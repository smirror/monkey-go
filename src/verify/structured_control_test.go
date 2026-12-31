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

func TestStructuredExitsZ3(t *testing.T) {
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
		diagnostic        bool
	}{
		{"guarded return", "fn f(x:i64){if x==0{return true}; x/x==1}", "f(0)", 0, verify.Verified, "true", false},
		{"both arms return", "fn f(c:Bool)->Bool{if c{return true}else{return true}}", "f(false)", 0, verify.Verified, "true", false},
		{"normal value branch", "fn g(c:Bool)->i64{if c{return 3}else{4}}; fn f(c:Bool){g(c)==(if c{3}else{4})}", "f(false)", 0, verify.Verified, "true", false},
		{"unconditional return", "fn f()->Bool{return true; (1/0)==0}", "f()", 0, verify.Verified, "true", false},
		{"before return error", "fn f()->Bool{let n=1/0; return true}", "f()", 0, verify.Failed, "", true},
		{"while return avoids cutoff", "fn g()->i64{while true{return 9}; 0}; fn f(){g()==9}", "f()", 1, verify.Verified, "true", false},
		{"range return", "fn g(c:Bool)->i64{for i in range(3){if c{return i}}; 7}; fn f(c:Bool){g(c)==(if c{0}else{7})}", "f(false)", 3, verify.Verified, "true", false},
		{"array return", "fn g()->i64{for x in [2,3,4]{return x}; 0}; fn f(){g()==2}", "f()", 1, verify.Verified, "true", false},
		{"bare Unit return", "fn g(c:Bool)->Unit{if c{return}; ()}; fn f(c:Bool){g(c)==()}", "f(true)", 0, verify.Verified, "true", false},
		{"return preserves local value", "fn g(c:Bool)->i64{let n=1; if c{return n}; let n=2; n}; fn f(c:Bool){let v=g(c); v==(if c{1}else{2})}", "f(false)", 0, verify.Verified, "true", false},
		{"label break", "fn f(){let mut n=0; outer: for i in range(10){while true{n+=1; break outer}; n+=100}; n==1}", "f()", 1, verify.Verified, "true", false},
		{"label continue", "fn f(){let mut n=0; outer: for i in [1,2,3]{while true{n+=i; continue outer}; n+=100}; n==6}", "f()", 3, verify.Verified, "true", false},
		{"label self", "fn f(){let mut n=0; again: while true{n+=1; if n==2{break again}; continue again}; n==2}", "f()", 2, verify.Verified, "true", false},
		{"nested return and break", "fn g(c:Bool)->i64{outer: for i in range(3){for j in range(3){if c{return 5}else{break outer}}}; 7}; fn f(c:Bool){g(c)==(if c{5}else{7})}", "f(false)", 1, verify.Verified, "true", false},
		{"outer cutoff still checked", "fn f(){outer: for i in range(4){while true{continue outer}}; true}", "f()", 3, verify.Failed, "true", false},
		{"false return property", "fn f(c:Bool){if c{return false}; true}", "f(true)", 0, verify.Failed, "false", false},
		{"tagged return", "fn g(c:Bool)->Result<i64,Bool>{if c{return err(true)}; ok(9)}; fn f(c:Bool){let r=g(c); if c{r.errorValue().unwrapOr(false)}else{r.unwrapOr(0)==9}}", "f(true)", 0, verify.Verified, "true", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := engine.NewSession(engine.Options{Typed: true}).Execute("structured.mk", tc.source+"; "+tc.run)
			if tc.diagnostic {
				if len(rt.Diagnostics) == 0 {
					t.Fatal("expected interpreter diagnostic")
				}
			} else if len(rt.Diagnostics) != 0 || rt.Value == nil || rt.Value.Inspect() != tc.runtime {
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
