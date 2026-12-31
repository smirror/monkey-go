package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)

func TestMapInputViews(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(m:HashMap<String,i64>){m.len()==m.keys().len() && m.values().len()==m.entries().len() && m.len()==m.values().len()}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){m.len()==0 || m.get(m.keys().first().unwrapOr(0))==m.values().first()}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){m.len()==0 || m.get(m.keys().first().unwrapOr(""))==m.values().first()}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){!m.contains("a") || m.len()>0}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){m.len()==0}`, verify.Failed},
		{`fn f(m:HashMap<String,i64>){m.len()==1}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>){m.len()<=2}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>){m.keys()!=[2,1] && m.keys()!=[1,1]}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){m.keys()!=["é","z"]}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){m!={"aa":3,"a":5} || m.keys()==["a","aa"] && m.entries()==[("a",5),("aa",3)] && m.values()==[5,3]}`, verify.Verified},
		{`fn f(m:HashMap<String,i64>){let a=m.remove("a").merge({"b":1});a.entries().len()==a.len() && a.len()>0}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){let n={1:2}.merge(m);n.keys().len()>0}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){m!={1:0} || {1:1}.merge(m).entries()==[(1,0)]}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){m!={1:0} || {1:1}.merge(m).entries()==[(1,1)]}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>,b:Bool){let n=if b{m}else{{1:2}};n.len()==n.values().len()}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>,b:Bool){let n=match b{true=>m,false=>{{1:2}}};n.len()==n.keys().len()}`, verify.Verified},
		{`fn f(m:HashMap<u8,i64>,i:u8){let mut n=m;n[i]=2;n.values().len()>0}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>,i:i64){let mut n=m;let x=n.len();n[i]=2;x==n.len()}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>){let mut n=m;let a=n.values();n[2]=1;m!={2:0} || (a==[0] && n.values()==[1])}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){let n=m.remove(0);n.len()==m.len()}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>){m.merge({1:1/0}).keys().len()>=0}`, verify.Failed},
		{`fn f(m:HashMap<i64,i64>){true || m.merge({1:1/0}).values().len()==0}`, verify.Verified},
		{`fn f(m:HashMap<u128,i64>){let k:u128=18446744073709551616;let z:u128=1;m!={k:1,z:2} || m.entries()==[(z,2),(k,1)]}`, verify.Verified},
		{`type K u128;type M HashMap<K,i64>;fn f(m:M){let x=underlying(m);x.keys().len()==x.entries().len()}`, verify.Verified},
		{`type K String;fn f(m:HashMap<K,i64>){m.keys().len()==m.len()}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>,n:HashMap<i64,i64>){let a=m.merge(n);!n.contains(7) || a.entries().len()>0}`, verify.Verified},
		{`fn f(m:HashMap<i64,i64>){let mut a=m;for i in range(2){a[i]=i};a.keys().len()>0}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			checkQuery(t, q, tc.want)
		})
	}
}

// Exercise a real parameter, not a literal projection. Check both directions:
// the interpreter agrees with the expected views, the SMT input admits those
// exact views (SAT), and cannot produce any other views (UNSAT).
func TestMapInputRuntimeWitness(t *testing.T) {
	for _, tc := range []struct{ typ, input, views string }{
		{`HashMap<i64,i64>`, `{1:5,-2:3}`, `m.len()==2 && m.keys()==[-2,1] && m.entries()==[(-2,3),(1,5)] && m.values()==[3,5]`},
		{`HashMap<String,i64>`, `{"b":3,"a":1}`, `m.len()==2 && m.keys()==["a","b"] && m.entries()==[("a",1),("b",3)] && m.values()==[1,3]`},
		{`HashMap<i64,Option<i64>>`, `{2:some(3),1:none()}`, `m.len()==2 && m.values()==[none(),some(3)]`},
		{`HashMap<i64,i64>`, `{2:3,-2:1,1:5}`, `m.entries()==[(-2,1),(1,5),(2,3)]`},
	} {
		t.Run(tc.input, func(t *testing.T) {
			// State the concrete input as a precondition. Hiding the equality
			// inside a short-circuit expression can make Z3 4.13.3 return
			// unknown for the satisfiable String-key witness.
			prefix := `fn given(m:` + tc.typ + `){m==` + tc.input + `};fn f(m:` + tc.typ + `){`
			positive := prefix + tc.views + `}`
			negative := prefix + `!(` + tc.views + `)}`
			assertMapRuntime(t, positive, tc.input, "true")
			assertMapRuntime(t, negative, tc.input, "false")
			opts := verify.Options{Function: "f", Requires: "given", Prove: true}
			proof, witness := build(t, positive, opts), build(t, negative, opts)
			checkQuery(t, witness, verify.Failed)
			checkQuery(t, proof, verify.Verified)
		})
	}
}

func assertMapRuntime(t *testing.T, source, input, want string) {
	t.Helper()
	got := engine.NewSession(engine.Options{Typed: true}).Execute("input.mk", source+`;f(`+input+`)`)
	if len(got.Diagnostics) != 0 || got.Value == nil {
		t.Fatalf("interpreter: %+v", got)
	}
	if got.Value.Inspect() != want {
		t.Fatalf("got %s, want %s", got.Value.Inspect(), want)
	}
}

func TestMapInputWitnessWithoutSolver(t *testing.T) {
	for _, tc := range []struct {
		source      string
		keys, items int
	}{
		{`fn f(m:HashMap<String,i64>){m.get("key")}`, 0, 0},
		{`fn f(m:HashMap<String,i64>){m.keys()}`, 1, 0},
		{`fn f(m:HashMap<i64,i64>){m.len()}`, 1, 0},
		{`fn f(m:HashMap<i64,i64>){m.entries()}`, 1, 1},
		{`fn id(m:HashMap<String,i64>){m};fn f(m:HashMap<String,i64>){let n=id(m);(m.keys(),n.values(),m.values(),n.entries(),m.len())}`, 1, 2},
		{`fn f(m:HashMap<i64,i64>){let mut n=m;let old=n.keys();n[1]=3;(old,n.values(),n.remove(2).entries())}`, 3, 2},
		{`fn f(m:HashMap<String,i64>,n:HashMap<String,i64>){(m.keys(),n.keys(),m.merge(n).keys())}`, 3, 0},
	} {
		q := build(t, tc.source, verify.Options{Function: "f", MaxLoopIterations: 1})
		if strings.Count(q.SMTLIB, "(declare-const mapKeys") != tc.keys || strings.Count(q.SMTLIB, "(declare-const mapItems") != tc.items {
			t.Fatal(q.Script())
		}
	}
}

func TestMapInputRulesWithoutSolver(t *testing.T) {
	const source = `fn f(m:HashMap<String,i64>){(m.keys(),m.entries(),m.values())}`
	q := build(t, source, verify.Options{Function: "f"})
	for _, rule := range []string{
		"(Seq (Seq (_ BitVec 8)))", "(mapByteLE (seq.nth mapKeys", "(distinct (seq.nth mapKeys",
		"(select m (seq.nth mapKeys", "(store m (seq.nth mapKeys", "(= m ((as const (Array",
		"(= (seq.len mapItems", "(= (seq.nth mapItems", "(select p0 (seq.nth mapKeys",
	} {
		if !strings.Contains(q.SMTLIB, rule) {
			t.Fatalf("missing %q in %s", rule, q.Script())
		}
	}
	for line := range strings.Lines(q.SMTLIB) {
		if strings.HasPrefix(line, "(define-fun ") && strings.Contains(line, " n)") {
			t.Fatalf("unbound count in %s", line)
		}
	}
}
