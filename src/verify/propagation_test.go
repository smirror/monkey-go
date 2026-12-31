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

func TestPropagationZ3(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source, run, want string
		failed                  bool
	}{
		{"option success", "fn g(x:Option<i64>)->Option<i64>{let n=x?; some(n+1)}; fn f(){g(some(41)).unwrapOr(0)==42}", "f()", "true", false},
		{"option absence", "fn g(x:Option<i64>)->Option<i64>{let n=x?; some(n/0)}; fn f(){g(none())==none()}", "f()", "true", false},
		{"nested strict", "fn g(x:Option<i64>)->Option<i64>{some(x?+1)}; fn f(){g(some(41)).unwrapOr(0)==42 && g(none())==none()}", "f()", "true", false},
		{"result preservation", "fn g(x:Result<i64,Bool>)->Result<i64,Bool>{ok(x?+1)}; fn f(){g(err(true)).errorValue().unwrapOr(false) && g(ok(41)).unwrapOr(0)==42}", "f()", "true", false},
		{"two operands", "fn g(a:Option<i64>,b:Option<i64>)->Option<i64>{some(a?+b?)}; fn f(){g(none(),some(1))==none() && g(some(1),none())==none() && g(some(1),some(2)).unwrapOr(0)==3}", "f()", "true", false},
		{"first error before failure", "fn g(x:Option<i64>)->Option<i64>{some(1/0+x?)}; fn f(){g(none())==none()}", "f()", "", true},
		{"failure before later error", "fn g(x:Option<i64>)->Option<i64>{some(x?+1/0)}; fn f(){g(none())==none()}", "f()", "true", false},
		{"operand error", "fn g()->Option<i64>{some(some(1/0)?)}; fn f(){g()==none()}", "f()", "", true},
		{"none statement", "fn g()->Option<i64>{none()?; some(1/0)}; fn f(){g()==none()}", "f()", "true", false},
		{"independent call failure", "fn g(x:Option<i64>)->Option<i64>{let n=x?; some(n+1)}; fn f(){let value=g(none()); value==none() && g(some(2))==some(3)}", "f()", "true", false},
		{"independent call success", "fn g(x:Option<i64>)->Option<i64>{let n=x?; some(n)}; fn f(){let v=g(some(9)); v.unwrapOr(0)==9 && g(none())==none()}", "f()", "true", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime := engine.NewSession(engine.Options{Typed: true}).Execute("propagation.mk", tc.source+"; "+tc.run)
			want := verify.Verified
			if tc.failed {
				want = verify.Failed
				if len(runtime.Diagnostics) == 0 {
					t.Fatal("expected interpreter diagnostic")
				}
			} else if len(runtime.Diagnostics) != 0 || runtime.Value == nil || runtime.Value.Inspect() != tc.want {
				t.Fatalf("interpreter: %+v", runtime)
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != want {
				t.Fatalf("got %+v %v; want %s\n%s", r, err, want, q.Script())
			}
		})
	}
}

func TestPropagationContracts(t *testing.T) {
	q := build(t, "fn f(x:Option<i64>)->Option<i64>{let n=x?; some(n)}; fn post(x:Option<i64>,r:Option<i64>){x==r}", verify.Options{Function: "f", Ensures: "post"})
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r, err := verify.Solve(ctx, q)
	if err != nil || r.Status != verify.Verified {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestRejectUnsupportedPropagationContexts(t *testing.T) {
	for _, source := range []string{
		"fn f(x:Option<i64>)->Option<i64>{if false{print(x?)}; some(1)}",
		"fn f()->Option<i64>{for i in none()?{print(1)};some(1)}",
		"macro emit(v){print(v)};fn f(x:Option<i64>)->Option<i64>{emit(x?); some(1)}",
		"let mut a=[1]; fn f(x:Option<i64>)->Option<i64>{a[x?]=2; some(1)}",
		"fn f(x:Option<i64>)->Option<Bool>{some([[1]][2,if true{print(1);x?}else{0}]==none())}",
	} {
		checked := engine.AnalyzeTypes("propagation.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := verify.Build(checked, verify.Options{Function: "f", MaxLoopIterations: 3}); err == nil {
			t.Fatalf("accepted %s", source)
		}
	}
}
