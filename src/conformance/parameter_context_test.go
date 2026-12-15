package conformance

import (
	"bytes"
	"testing"

	"monkey-go/src/engine"
)

func TestParameterUseContext(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"fn size(xs){xs.len()};size([1,2])", "2"},
		{"fn trim(s){s.trim()};trim(\" hi \")", "hi"},
		{"fn head(xs){xs.get(0).unwrapOr(0)};head([1,2])", "1"},
		{"fn head(xs){xs[0]};head([1])", "1"},
		{"fn inc(xs){xs.map(fn(x){x+1})}; inc([1,2])", "[2, 3]"},
		{"fn apply(f,x){f(x)}; apply(fn(n:i64){n+1},41)", "42"},
		{"fn apply(f,lazy x){f(x)};let mut k=0;apply(fn(lazy n:i64){n+n},k+=1)+k", "5"},
		{"let f = fn(g) { g(1) }; f(fn(x) { x })", "1"},
		{"fn apply(f,x){f(x)}; apply(fn(n){n+1},41)", "42"},
		{"struct P{x:i64};fn value(p){p.x};value(P{x:3})", "3"},
		{"struct Box[T]{value:T};fn get(b){b.value};get(Box{value:42})", "42"},
		{"fn a(x){x.len()};fn b(x){a(x)};b(\"x\")", "1"},
		{"fn lenPair(x,y){(x.len(),y)};(lenPair(\"a\",1),lenPair(\"b\",true))", "((1, 1), (1, true))"},
		{"fn coll(xs){xs.take(2).collect()};coll([1,2,3].iter())", "[1, 2]"},
		{"fn firstTwo(xs){xs[:2]};firstTwo([3,4,5])", "[3, 4]"},
		{"fn sum(xs){let mut n=0;for x in xs{n+=x};n};sum([1,2,3])", "6"},
		{"fn sum(xs){let mut n=0;for x in xs{n+=x};n};sum(range(4))", "6"},
		{"fn read(xs){xs.get(\"key\")};read({\"key\":2})", "Some(2)"},
		{"fn sorted(xs){xs.sort()};sorted([3,2,1])", "[1, 2, 3]"},
		{"fn total(x){x.sum(0)};total([1,2;3,4])", "[4, 6]"},
		{`fn sizes(xs){xs.map(fn(s){s.len()})};sizes(["a","bc"])`, "[1, 2]"},
		{`fn a(x){x.len()};a([1]);a(["x","y"])`, "2"},
		{`enum Value{A(i64),B};fn read(x){match x{Value.A(n)=>n,Value.B=>0}};read(Value.A(1))`, "1"},
		{`fn use(x){match x{Some(v)=>v,None=>0}};use(some(42))`, "42"},
		{"fn view(x){x.shape()};view(Tensor.zeros[i64]([2,3]))", "[2, 3]"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkValue(t, tc.source, tc.want) })
	}
}
func TestParameterRetryPreservesSession(t *testing.T) {
	for _, newSession := range []Factory{checkedInterpreter, checkedVM} {
		var out bytes.Buffer
		s := newSession(engine.Options{Stdout: &out})
		run := func(source string) Outcome {
			out.Reset()
			return snapshot(s.Execute("entry.mk", source), out.String())
		}
		first := run(`fn size(xs){xs.len()}; size([1])`)
		if first.Value == nil || first.Value.Inspect != "1" {
			t.Fatal(first)
		}
		bad := run(`print("early");fn size(x){x.len()};size([1]);size(3)`)
		if len(bad.Diagnostics) == 0 || bad.Stdout != "" {
			t.Fatal(bad)
		}
		next := run(`size(["a","b"])`)
		if next.Value == nil || next.Value.Inspect != "2" {
			t.Fatal(next)
		}
	}
}

func TestParameterRetryWithImportedNominal(t *testing.T) {
	c := Case{Name: "imported parameter", Entry: "entry.mk", Modules: map[string]string{
		"lib.mk": `print("init");struct P{x:i64};{"P":P,"p":P{x:42}}`,
	}, Steps: []Step{
		{File: "entry.mk", Source: `let lib=import("lib.mk");struct P{y:Bool};fn read(p){p.x};read(lib.p)`, Want: Outcome{Value: &Value{"INTEGER", "42"}, Stdout: "init\n"}},
		{File: "entry.mk", Source: `fn access(m){m.p.x};access(lib)`, Want: Outcome{Value: &Value{"INTEGER", "42"}}},
	}}
	for _, factory := range []Factory{checkedInterpreter, checkedVM} {
		if err := c.Run(factory); err != nil {
			t.Fatal(err)
		}
	}
}
