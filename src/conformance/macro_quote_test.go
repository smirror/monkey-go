package conformance

import (
	"strings"
	"testing"
)

func TestMacroExpressionParameters(t *testing.T) {
	checkValue(t, `macro remember(name: ident, value: expr) { let name = value }; remember(saved, 40+2); saved`, "42")
	checkValue(t, `macro first(x: expr, ignored: expr) { x }; first(42, missing())`, "42")
	checkValue(t, `macro twice(x: expr) quote { unquote(x)+unquote(x) }; twice(21)`, "42")
}

func TestQuotedMacroExpansion(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`macro add(x) quote { fn(x:i64) { x+unquote(x) } };let x=12;let f=add(x+1);f(29)`, "42"},
		{`let x=10;macro pair(x) quote { (x, unquote(x)) } fn test(x:i64){pair(x)} test(32)`, "(10, 32)"},
		{`let multiply=macro(a,b) quote {unquote(a)*unquote(b)};const c=multiply(3+4,6);c`, "42"},
		{`macro sum(xs) quote {let mut n=0;for xs in unquote(xs){n+=xs};n};sum([10,20,12])`, "42"},
		{`macro inc(x) quote { unquote(x)+=1 };let mut a=[41];inc(a[0]);a`, "[42]"},
		{`macro m(i64) quote {fn id<T>(x:T)->T{x};id<i64>(unquote(i64))};m(42)`, "42"},
		{`macro show(x) quote { f"arg={unquote(x):04d}" };show(42)`, "arg=0042"},
		{`macro relay(x) quote {if let Some(x)=unquote(x){x+1}else{0}};relay(some(41))`, "42"},
		{`macro ignore(x) quote {42};macro recur(){recur()};ignore(recur())`, "42"},
		{`macro twice(x) quote {unquote(x)+unquote(x)};let mut n=0;fn tick(){n+=1;n};(twice(tick()),n)`, "(3, 2)"},
		{`macro pass(x) quote {unquote(x)};fn unquote(x:i64){x*2} pass(unquote(21))`, "42"},
		{`fn quote(x:i64){x+1} fn unquote(x:i64){x*2} macro old(x){quote(unquote(x))} old(3)`, "7"},
	} {
		checkValue(t, tc.source, tc.want)
	}
}

func TestQuotedMacroChecks(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`macro m(x) quote {unquote(read_file("a"))}`, "one macro parameter"},
		{`macro m(x) quote {unquote(x)};const a=m(print(42))`, "not allowed in a constant"},
		{`macro m(x) quote {unquote(x)+1};m("a")`, "operator +"},
		{`macro m(x) quote {unquote(x)};m(unknown)`, "identifier not found"},
		{`macro m(x) quote {m(unquote(x))};m(1)`, "exceeded 32 nested"},
	} {
		got := compareChecked(t, tc.source)
		if got.Stdout != "" || len(got.Diagnostics) != 1 {
			t.Fatal(tc, got)
		}
		if !strings.Contains(got.Diagnostics[0].Message, tc.want) {
			t.Fatal(tc, got)
		}
	}
}

func TestQuotedMacroAcrossSubmissions(t *testing.T) {
	run := checkedPair(t, Case{Name: t.Name()})
	run(Step{File: "def.mk", Source: `macro pass(x) quote { let x=7; unquote(x) }`})
	bad := run(Step{File: "bad.mk", Source: `macro pass(x) quote {unquote(print(42))}`})
	if len(bad.Diagnostics) != 1 || bad.Stdout != "" {
		t.Fatal(bad)
	}
	fail := run(Step{File: "source.mk", Source: "pass(\n  1/0\n)"})
	if len(fail.Diagnostics) != 1 {
		t.Fatal(fail)
	}
	if fail.Diagnostics[0].File != "source.mk" || fail.Diagnostics[0].Line != 2 {
		t.Fatal(fail)
	}
	got := run(Step{File: "use.mk", Source: `let x=42;pass(x)`})
	if got.Value == nil || got.Value.Inspect != "42" {
		t.Fatal(got)
	}
}
