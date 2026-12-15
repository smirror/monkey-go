package conformance

import (
	"strings"
	"testing"
)

func TestMacroTraces(t *testing.T) {
	for _, tc := range []struct{ source, stack string }{
		{`macro pass(x){x};pass(1/0)`, "pass"},
		{`macro outer(x){inner(x)};macro inner(x){x+1};fn fail(x:i64){10/x};fn entry(){outer(fail(0))};entry()`, "fail inner outer entry"},
		{`macro first(x){x};fn force(lazy x:i64){x};first(force(first(1/0)))`, "first force first"},
		{`macro a(x){x};a([0].map(fn(n){a(1/n)}))`, "a a"},
		{`macro make(){fn(n:i64){1/n}};let f=make();f(0)`, "f"},
		{`macro wrong(x){x/0};macro outer(x){wrong(x)};let it=[5].iter().map(fn(n){outer(n)});it.collect()`, "wrong outer"},
		{`macro yes(x){x};yes(42);1/0`, ""},
	} {
		got := compareChecked(t, tc.source)
		if len(got.Diagnostics) != 1 || got.Diagnostics[0].Message != "division by zero" {
			t.Fatal(got)
		}
		var names []string
		for _, frame := range got.Diagnostics[0].Stack {
			names = append(names, frame.Name)
		}
		if strings.Join(names, " ") != tc.stack {
			t.Fatal(tc.source, names)
		}
	}
}

func TestMacroTraceAcrossSubmissions(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name()})
	run(Step{File: "def.mk", Source: `macro divide(x){1/x}`})
	run(Step{File: "use.mk", Source: `fn f(x:i64){divide(x)}`})
	got := run(Step{File: "call.mk", Source: `f(0)`})
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].File != "def.mk" {
		t.Fatal(got)
	}
	stack := got.Diagnostics[0].Stack
	if len(stack) != 2 {
		t.Fatal(stack)
	}
	if stack[0].File != "use.mk" || stack[1].File != "call.mk" {
		t.Fatal(stack)
	}
	next := run(Step{File: "ok.mk", Source: `f(1)`})
	if next.Value == nil || next.Value.Inspect != "1" {
		t.Fatal(next)
	}
}
