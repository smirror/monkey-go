package crosscheck_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/verify"
	"monkey-go/src/verify/crosscheck"
	"strings"
	"testing"
)

func build(t *testing.T, source string, opts verify.Options) (*typecheck.Result, verify.Query) {
	t.Helper()
	checked := engine.AnalyzeTypes("crosscheck.mk", source)
	if len(checked.Diagnostics) > 0 {
		t.Fatal(checked.Diagnostics)
	}
	q, err := verify.Build(checked, opts)
	if err != nil {
		t.Fatal(err)
	}
	return checked, q
}

const withdraw = `fn f(balance:u8, amount:u8)->u8
    requires { amount <= balance }
    ensures(r) { r + amount == balance }
{ balance - amount }`

func TestExhaustive(t *testing.T) {
	for _, tc := range []struct {
		source string
		prove  bool
		count  int
		status verify.Status
		model  string
	}{
		{withdraw, false, 65536, verify.Verified, ""},
		{"fn f(x:i16){x < 32767}", true, 65536, verify.Failed, "((p0 32767))"},
		{"fn f(x:i8, b:Bool){if(b){-x}else{x}}", false, 512, verify.Failed, "((p0 (- 128))\n (p1 true))"},
		{"fn f(x:u8){x+1; x}", false, 256, verify.Failed, "((p0 255))"},
		{"fn f(x:i8){x == 0 || x/x == 1}", true, 256, verify.Verified, ""},
		{"fn f(x:i8){x % -1 == 0 && (x/3)*3 + (x%3) == x}", true, 256, verify.Verified, ""},
		{"fn f(x:i8){x / -1}", false, 256, verify.Failed, "((p0 (- 128)))"},
		{"fn f(x:i8)->i8 requires {1/x == 1} {x}", false, 256, verify.Failed, "((p0 0))"},
		{"fn f(x:u8)->u8 ensures(r){1 % r == 0} {x}", false, 256, verify.Failed, "((p0 0))"},
		{"fn f(x:Bool)->Bool ensures(r){r == !x} {!x}", true, 2, verify.Failed, "((p0 true))"},
		{"fn f(x:u8)->u8 requires{false} ensures(r){r!=r}{x/0}", false, 256, verify.Verified, ""},
		{"fn f(){false}", true, 1, verify.Failed, ""},
		{"fn f(){false}", false, 1, verify.Verified, ""},
		{"fn f(){9223372036854775807 + 1}", false, 1, verify.Failed, ""},
		{"fn f(){-9223372036854775808 / -1}", false, 1, verify.Failed, ""},
		{"fn f(x:u16){if (x == 0) {true} else {x/x == 1}}", true, 65536, verify.Verified, ""},
	} {
		t.Run(tc.source, func(t *testing.T) {
			opts := verify.Options{Function: "f", Prove: tc.prove}
			checked, q := build(t, tc.source, opts)
			r := verify.Result{Status: tc.status, Counterexample: tc.model}
			n, err := crosscheck.Check(t.Context(), checked, opts, crosscheck.Evidence{Query: q, Result: r})
			if err != nil || n != tc.count {
				t.Fatalf("checked %d: %v\n%s", n, err, q.Script())
			}
		})
	}
}

func assertRejection(t *testing.T, n int, err error, want string) {
	t.Helper()
	if n != 0 {
		t.Errorf("reported %d assignments on rejection", n)
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("expected %q, got %d, %v", want, n, err)
	}
}

func TestRejectCorruption(t *testing.T) {
	opts := verify.Options{Function: "f", Prove: true}
	checked, q := build(t, "fn f(x:u8){x > 1}", opts)
	result := verify.Result{Status: verify.Failed, Counterexample: "((p0 0))"}
	reject := func(q verify.Query, r verify.Result, want string) {
		t.Helper()
		n, err := crosscheck.Check(t.Context(), checked, opts, crosscheck.Evidence{Query: q, Result: r})
		assertRejection(t, n, err, want)
	}
	for _, tc := range []struct{ from, to, reason string }{
		// Both queries are SAT at 0. Inspecting only the witness misses x=1.
		{"(> p0 1)", "(>= p0 1)", "translation mismatch at ((p0 1))"},
		{"(<= p0 255)", "(<= p0 256)", "domain guards"},
		{"(> p0 1)", "(> p0 true)", "malformed"},
		{"(> p0 1)", "(> p0 (ite (= (div 1 0) 2) 1 2))", "indeterminate"},
		{"(> p0 1)", "(", "missing SMT operator"},
		{"(> p0 1)", "", "missing SMT term"},
		{"(> p0 1)", strings.Repeat("(not ", 65) + "true" + strings.Repeat(")", 65), "excessive depth"},
		{"(> p0 1)", "(ite true (> p0 1) 0)", "malformed"},
		{"(> p0 1)", "(ite 1 (> p0 1) true)", "malformed"},
		{"(> p0 1)", "(and (> p0 1) 1)", "malformed"},
		{"(> p0 1)", "(> p0 (- 2 1 0))", "malformed"},
		{"(> p0 1)", "(> p0 -1)", "atom"},
		{"(> p0 1)", "(> p0 01)", "atom"},
		{"(> p0 1)", "(> p0 v1)", "atom"},
		{"(> p0 1)", "(>= p0)", "malformed"},
		{"(> p0 1)", "(unknown p0 1)", "unsupported"},
		{"(> p0 1)", "(> p0 (div 1 0))", "indeterminate"},
		{"(> p0 1)", "(> p0 1) false", "trailing"},
		{"define-fun v1 () Bool", "define-fun v1 () Int", "sort mismatch"},
		{"define-fun v2", "define-fun v1", "expected definition"},
	} {
		bad := q
		bad.SMTLIB = strings.Replace(q.SMTLIB, tc.from, tc.to, 1)
		if bad.SMTLIB == q.SMTLIB {
			t.Fatal("mutation not applied", tc.from)
		}
		reject(bad, result, tc.reason)
	}
	bad := q
	bad.Inputs = nil
	reject(bad, result, "input count")
	bad.Inputs = []verify.Input{{Name: "y", Symbol: "p0"}}
	reject(bad, result, "input map")
	bad = q
	bad.SMTLIB += "(assert false)\n"
	reject(bad, result, "trailing commands")
	bad.SMTLIB = q.SMTLIB[:strings.LastIndex(q.SMTLIB, "(assert")]
	reject(bad, result, "incomplete")
	reject(q, verify.Result{Status: verify.Unknown}, "inconclusive")
	reject(q, verify.Result{Status: verify.Verified}, "solver mismatch")
	for _, model := range []string{"", " \t\n", "((p0 2))", "((p0 256))", "((p1 0))", "((p0 0) (p0 0))", "((p0 0)) extra", "((p0\u00a00))"} {
		reject(q, verify.Result{Status: verify.Failed, Counterexample: model}, "counterexample")
	}
	checked, q = build(t, "fn f(x:u8){x >= 0}", opts)
	reject(q, result, "solver mismatch")
}

func TestRejectIncomplete(t *testing.T) {
	opts := verify.Options{Function: "f"}
	result := verify.Result{Status: verify.Verified}
	for _, src := range []string{
		"fn f(x:i32){x-x}", "fn f(x:u8,y:u8,b:Bool){x}", "fn f(x:f32){x}",
		"fn g(){true};fn f(){if(false){g()}else{true}}", "fn f(x:u8){x & x}", "fn f(x:u8){let y=x;y}",
	} {
		checked, q := build(t, src, opts)
		if n, err := crosscheck.Check(t.Context(), checked, opts, crosscheck.Evidence{Query: q, Result: result}); n != 0 || err == nil {
			t.Fatal("accepted", src)
		}
	}
	checked, q := build(t, withdraw, opts)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if n, err := crosscheck.Check(ctx, checked, opts, crosscheck.Evidence{Query: q, Result: result}); n != 0 || err != context.Canceled {
		t.Fatal(n, err)
	}
}

func TestRejectUnsupportedSource(t *testing.T) {
	for _, tc := range []struct {
		src  string
		opts verify.Options
		want string
	}{
		{"let = 1", verify.Options{Function: "f"}, "static analysis"},
		{"fn f(){true}", verify.Options{Function: "other"}, "unknown function"},
		{"fn f(){true}", verify.Options{Function: "f", Requires: "pre"}, "external contracts"},
		{"fn f(){true}", verify.Options{Function: "f", MaxLoopIterations: 1}, "unrolling"},
		{"let mut f=fn(){true}", verify.Options{Function: "f"}, "immutable top-level"},
		{"fn f<T>(x:T){x}", verify.Options{Function: "f"}, "monomorphic"},
		{"fn f(mut x:u8){x}", verify.Options{Function: "f"}, "immutable eager"},
		{"fn f(x:f32){true}", verify.Options{Function: "f"}, "input type"},
		{"fn f(){1}", verify.Options{Function: "f", Prove: true}, "requires Bool"},
		{"fn f(){1.5==1.5}", verify.Options{Function: "f"}, "expression type"},
		{"fn f(x:u8)->u8 requires{(x & x)==x}{x}", verify.Options{Function: "f"}, "unsupported source node"},
	} {
		checked := engine.AnalyzeTypes("unsupported.mk", tc.src)
		_, err := crosscheck.Check(t.Context(), checked, tc.opts, crosscheck.Evidence{})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %s, got %v", tc.src, tc.want, err)
		}
	}
}
