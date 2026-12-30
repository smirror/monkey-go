package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func build(t *testing.T, source string, opts verify.Options) verify.Query {
	t.Helper()
	checked := engine.AnalyzeTypes("verify.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	q, err := verify.Build(checked, opts)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

const withdrawal = `
fn allowed(balance:u64, amount:u64) { amount <= balance }
fn withdraw(balance:u64, amount:u64) { balance - amount }
fn conserved(balance:u64, amount:u64, result:u64) { result + amount == balance }
`

func TestBuildContractQuery(t *testing.T) {
	q := build(t, withdrawal, verify.Options{Function: "withdraw", Requires: "allowed", Ensures: "conserved"})
	for _, want := range []string{"(set-logic QF_NIA)", "(declare-const p0 Int)", "18446744073709551615", "(check-sat)", "(- p0 p1)"} {
		if !strings.Contains(q.Script(), want) {
			t.Fatalf("missing %q in %s", want, q.Script())
		}
	}
	if len(q.Inputs) != 2 || q.Inputs[0].Name != "balance" || q.Inputs[1].Name != "amount" {
		t.Fatalf("input map: %+v", q.Inputs)
	}
}

func TestBoundMethodVerificationBoundary(t *testing.T) {
	checked := engine.AnalyzeTypes("bound.mk", "struct P{x:i64};method P.value(self){self.x};fn f(p:P){let read=p.value;read()==p.x}")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	_, err := verify.Build(checked, verify.Options{Function: "f", Prove: true})
	if err == nil || !strings.Contains(err.Error(), "bound method values") {
		t.Fatalf("expected explicit bound method diagnostic, got %v", err)
	}
}

func TestRejectDeferredStatements(t *testing.T) {
	for _, source := range []string{
		"fn clean(){()}; fn f(){defer clean(); 42}",
		"fn g(){defer { () }; 42}; fn f(){g()}",
		"fn clean(){()}; fn f(b:Bool)->i64{if b {defer clean(); return 1}; 0}",
	} {
		checked := engine.AnalyzeTypes("verify.mk", source)
		if len(checked.Diagnostics) != 0 {
			t.Fatal(checked.Diagnostics)
		}
		_, err := verify.Build(checked, verify.Options{Function: "f"})
		if err == nil || !strings.Contains(err.Error(), "verification unsupported: defer") {
			t.Fatalf("%s: expected defer diagnostic, got %v", source, err)
		}
	}
	build(t, "fn defer(){()}; fn f(){defer(); 42}", verify.Options{Function: "f"})
}

func TestRejectUnsupportedVerification(t *testing.T) {
	for _, tc := range []struct {
		source  string
		options verify.Options
	}{
		{"struct Vec<const N>{data:Array<i64> shape(N)};fn f(){Vec<2>{data:[1]}}", verify.Options{Function: "f"}},
		{"fn f(x:String){i64(x)}", verify.Options{Function: "f"}},
		{"let mut n=1; fn f(x:i64){n+x}", verify.Options{Function: "f"}},
		{"fn f(x:i64){let mut n=x; n+=1; n}", verify.Options{Function: "f"}},
		{"fn f(it:Iterator<i64>){it.zip(it).enumerate()}", verify.Options{Function: "f"}},
		{"fn f(x:i64){Iterator.unfold(x,fn(n){some((n,n+1))})}", verify.Options{Function: "f"}},
		{"fn f(x:String){x.iter()}", verify.Options{Function: "f"}},
		{"fn f(m:{i64:i64}){m.entries()}", verify.Options{Function: "f"}},
		{`fn f(x:i64){f"value={x}"}`, verify.Options{Function: "f"}},
		{"fn f(){input_stream().next()}", verify.Options{Function: "f"}},
		{"fn f(x:Stream<String>){x.close()}", verify.Options{Function: "f"}},
		{"fn f(){input_stream().use(fn(x){x.next()})}", verify.Options{Function: "f"}},
		{`macro pass(x) quote {unquote(x)};fn f(n:i64){pass(print(n))}`, verify.Options{Function: "f"}},
		{`macro set(x){x+=1};fn f(n:i64){let mut i=n;set(i);i}`, verify.Options{Function: "f", MaxLoopIterations: 1}},
		{`macro expose(name:ident,value){let name=value;name};fn f(x:i64){expose(saved,x);saved==x}`, verify.Options{Function: "f", Prove: true}},
		{`macro leave(){return true};fn f()->Bool{leave();false}`, verify.Options{Function: "f", Prove: true}},
		{"fn f(x:i64){print(x); x}", verify.Options{Function: "f"}},
		{"fn f(x:i64)->i64{f(x)}", verify.Options{Function: "f"}},
		{"fn f<T>(x:T){x}", verify.Options{Function: "f"}},
		{"fn f(x:i64){x}", verify.Options{Function: "f", Prove: true}},
		{"fn f(x:i64){x}; fn pre(x:Bool){x}", verify.Options{Function: "f", Requires: "pre"}},
		{"fn f(x:i64){x}; let f=1", verify.Options{Function: "f"}},
	} {
		t.Run(tc.source, func(t *testing.T) {
			r := engine.AnalyzeTypes("verify.mk", tc.source)
			if len(r.Diagnostics) != 0 {
				t.Fatal(r.Diagnostics)
			}
			if _, err := verify.Build(r, tc.options); err == nil {
				t.Fatal("unsupported program accepted")
			}
		})
	}
	if _, err := verify.Build(engine.AnalyzeTypes("bad.mk", "let = 1"), verify.Options{Function: "f"}); err == nil {
		t.Fatal("accepted failed type analysis")
	}
}

func TestZ3Verification(t *testing.T) {
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("optional z3 executable not installed")
	}
	for _, tc := range []struct {
		name, source string
		options      verify.Options
		want         verify.Status
	}{
		{"withdrawal", withdrawal, verify.Options{Function: "withdraw", Requires: "allowed", Ensures: "conserved"}, verify.Verified},
		{"underflow", withdrawal, verify.Options{Function: "withdraw"}, verify.Failed},
		{"average overflow", "fn avg(a:u8,b:u8){(a+b)/2}", verify.Options{Function: "avg"}, verify.Failed},
		{"zero division", "fn f(a:i64,b:i64){a/b}", verify.Options{Function: "f"}, verify.Failed},
		{"guarded division", "fn f(x:u8)->u8{if(x==0){0}else{x/x}}", verify.Options{Function: "f"}, verify.Verified},
		{"short circuit", "fn f(x:i64){x==0 || x/x==1}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"signed division", "fn f(){(-5/2)==(-2) && (-5%2)==(-1) && (5%(-2))==1}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"min remainder", "fn f(){(-9223372036854775808 % -1)==0}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"min division", "fn f(){-9223372036854775808 / -1}", verify.Options{Function: "f"}, verify.Failed},
		{"negate min", "fn f(x:i8){-x}", verify.Options{Function: "f"}, verify.Failed},
		{"wide integer", "fn f(x:u128){x-x}", verify.Options{Function: "f"}, verify.Verified},
		{"wide literal", "fn f()->u128{340282366920938463463374607431768211455}", verify.Options{Function: "f"}, verify.Verified},
		{"unused intermediate overflow", "fn f(x:u8){x+1; x}", verify.Options{Function: "f"}, verify.Failed},
		{"local and helper", "fn sub(x:u64){x-x}; fn f(x:u64){let y=sub(x); return y==0;}", verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"false property", "fn f(x:i64){x>0}", verify.Options{Function: "f", Prove: true}, verify.Failed},
		{"unsafe precondition", "fn pre(x:i64){1/x==1}; fn f(x:i64){x}", verify.Options{Function: "f", Requires: "pre"}, verify.Failed},
		{"false postcondition", "fn f(x:i64){x}; fn post(x:i64,r:i64){r!=x}", verify.Options{Function: "f", Ensures: "post"}, verify.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := build(t, tc.source, tc.options)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			r, err := verify.Solve(ctx, q)
			if err != nil || r.Status != tc.want {
				t.Fatalf("got %+v, %v; want %s\n%s", r, err, tc.want, q.Script())
			}
			if r.Status == verify.Failed && len(q.Inputs) > 0 && r.Counterexample == "" {
				t.Fatal("missing counterexample for small test")
			}
		})
	}
}
