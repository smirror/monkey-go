package verify_test

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

var taggedProofs = []struct {
	source string
	want   verify.Status
}{
	{`fn f(a:Option<i64>){a.map(fn(x){x>0}).isSome()==a.isSome()}`, verify.Verified},
	{`fn f(a:Option<i64>){a.andThen(fn(x){none()})==none()}`, verify.Verified},
	{`fn f(a:Option<i64>){a.orElse(fn(){some(7)})==some(a.unwrapOr(7))}`, verify.Verified},
	{`fn divide(a:Option<i64>){a.map(fn(x){x/0})};fn f(a:Option<i64>){a.isSome() || divide(a)==none()}`, verify.Verified},
	{`fn f(a:Option<i64>){a.map(fn(x){42/x}).isSome()==a.isSome()}`, verify.Failed},
	{`fn f(a:Option<u8>){a.map(fn(x){x+1}).isSome()==a.isSome()}`, verify.Failed},
	{`fn f(r:Result<i64,Bool>){r.map(fn(x){x>0}).errorValue()==r.errorValue()}`, verify.Verified},
	{`fn f(r:Result<i64,Bool>){r.mapErr(fn(e){!e}).unwrapOr(0)==r.unwrapOr(0)}`, verify.Verified},
	{`fn f(r:Result<i64,Bool>){r.andThen(fn(x){err(x)})==if r.isOk(){err(r.unwrapOr(0))}else{err(r.errorValue().unwrapOr(false))}}`, verify.Verified},
	{`fn f(r:Result<i64,Bool>){r.orElse(fn(e){ok(e)}).isOk()}`, verify.Verified},
	{`fn f(r:Result<i64,Bool>){r.isOk() || r.andThen(fn(x){ok(x/0)})==r}`, verify.Verified},
	{`fn f(r:Result<i64,Bool>){r.mapErr(fn(e){!e})==r}`, verify.Failed},
	{`fn f(r:Result<i64,i64>){r.orElse(fn(e){ok(10/e)}).isOk()}`, verify.Failed},
}

func TestTaggedProofs(t *testing.T) {
	for _, tc := range taggedProofs {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, tc.want)
		})
	}
}

var taggedExamples = []struct {
	source, want string
}{
	{`fn double(x:i64){x*2};fn f(){some(21).map(double).orElse(fn(){some(1/0)})==some(42)}`, "true"},
	{`fn f(){some(1).map(fn(x){none()})==some(none())}`, "true"},
	{`fn f(){let a:Option<i64>=none();a.map(fn(x){x/0}).andThen(fn(x){some(x/0)})==none()}`, "true"},
	{`fn fallback(){some(42)};fn f(){none().map(fn(x:i64){x/0}).orElse(fallback)==some(42)}`, "true"},
	{`fn f(){none().andThen(fn(x:i64){some(x/0)})==none()}`, "true"},
	{`fn f(){some(2).andThen(fn(x){some(x+1)})==some(2)}`, "false"},
	{`fn f(){let a:Option<i64>=none();a.orElse(fn(){some(1/0)}).isSome()}`, "division by zero"},
	{`fn f(){some(1/0).orElse(fn(){some(0)}).isSome()}`, "division by zero"},
	{`fn f(){some(0).andThen(fn(x){some(1/x)}).isSome()}`, "division by zero"},
	{`fn f(){some(0).map(fn(x){42/x}).isSome()}`, "division by zero"},
	{`fn f(){let r:Result<i64,Bool>=err(true);r.map(fn(x){x/0}).andThen(fn(x){ok(x/0)})==err(true)}`, "true"},
	{`fn f(){let r:Result<i64,i64>=err(7);let skipped=r.map(fn(x){x/0}).andThen(fn(x){ok(x/0)});skipped.mapErr(fn(e){e-1}).orElse(fn(e){ok(e)})==ok(6)}`, "true"},
	{`fn f(){ok(2).map(fn(x){err(x)})==ok(err(2))}`, "true"},
	{`fn f(){let r:Result<i64,i64>=ok(7);r.mapErr(fn(e){e/0}).orElse(fn(e){ok(e/0)})==ok(7)}`, "true"},
	{`fn f(){ok(3).andThen(fn(x){err(x)}).mapErr(fn(e){e*2}).orElse(fn(e){ok(e+1)})==ok(7)}`, "true"},
	{`fn f(){err(7).map(fn(x:i64){x/0})==err(7) && ok(3).mapErr(fn(e:i64){e/0})==ok(3)}`, "true"},
	{`fn f(){let r:Result<i64,Bool>=err(false);r.andThen(fn(x){err(x)})==err(false)}`, "true"},
	{`fn f(){let r:Result<i64,Bool>=ok(9);r.orElse(fn(e){ok(e)})==ok(9)}`, "true"},
	{`fn id<T>(x:T)->T{x};fn f(){some(4).map(id)==some(4) && err(true).mapErr(id)==err(true)}`, "true"},
	{`fn copy<T>(x:Option<T>){x.map(fn(v){v})};fn f(){copy(some(4))==some(4)}`, "true"},
	{`fn positive(n:i64){n>0};fn f(){ok(2).map(positive)==ok(false)}`, "false"},
	{`fn divide(n:i64){10/n};fn f(){err(0).mapErr(divide)==err(0)}`, "division by zero"},
	{`fn f(){ok(0).map(fn(x){1/x}).isOk()}`, "division by zero"},
	{`fn f(){ok(2).andThen(fn(x){let ignored=x/0;ok(x)}).isOk()}`, "division by zero"},
	{`fn f(){err(0).orElse(fn(e){ok(1/e)}).isOk()}`, "division by zero"},
}

func TestTaggedExamples(t *testing.T) {
	for _, tc := range taggedExamples {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			program := tc.source + `; f()`
			checkTaggedResult(t, engine.NewSession(engine.Options{Typed: true}).Execute("tagged.mk", program), tc.want)
			checkTaggedResult(t, vmrepl.NewSession(vm.Options{}).Execute("tagged.mk", program), tc.want)
			want := verify.Failed
			if tc.want == "true" {
				want = verify.Verified
			}
			checkQuery(t, q, want)
		})
	}
}

func checkTaggedResult(t *testing.T, r engine.Result, want string) {
	t.Helper()
	if want == "division by zero" {
		if len(r.Diagnostics) == 0 {
			t.Fatalf("expected runtime error %q, got %v", want, r.Value)
		}
		if r.Diagnostics[0].Kind != diagnostic.Runtime || !strings.Contains(r.Diagnostics[0].Message, want) {
			t.Fatalf("got %+v, want %s", r, want)
		}
		return
	}
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	if r.Value == nil || r.Value.Inspect() != want {
		t.Fatalf("got %+v, want %s", r, want)
	}
}

var taggedRejected = []struct{ source, reason string }{
	{`fn cb(n:i64){n};fn f(cb:fn(i64)->i64){some(2).map(cb)}`, "tagged callback"},
	{`fn make(){let n=1/0;fn(x:i64){x}};fn f(){none().map(make())}`, "tagged callback"},
	{`fn f(a:i64){some(2).andThen(fn(x){some(x+a)})}`, "nonlocal"},
	{`fn f(){err(2).mapErr(fn(lazy e){e})}`, "immutable eager"},
	{`fn log(x:i64){print(x);ok(x)};fn f(){ok(1).andThen(log)}`, "builtin"},
	{`fn f(n:i64){some(print(n)).map(fn(x){x})}`, "builtin"},
}

func TestTaggedUnsupported(t *testing.T) {
	for _, tc := range taggedRejected {
		t.Run(tc.source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("tagged.mk", tc.source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			_, err := verify.Build(checked, verify.Options{Function: "f"})
			if err == nil {
				t.Fatalf("expected rejection: %s", tc.reason)
			}
			if !strings.Contains(err.Error(), "tagged.mk:1:") || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %v, want located %q", err, tc.reason)
			}
		})
	}
}
