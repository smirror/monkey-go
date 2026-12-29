package conformance

import (
	"strings"
	"testing"

	"monkey-go/src/formatter"
)

func TestComputedComparisonLists(t *testing.T) {
	const prefix = `fn one()->i64{1}; let x=2; let y=3; `
	const pair = `fn pair(a:Bool,b:Bool){(a,b)};`
	for _, tc := range []struct{ src, want string }{
		{prefix + `[one()<x,y>(0)]`, "[true, true]"},
		{prefix + pair + `pair(one()<x,y>(0))`, "(true, true)"},
		{prefix + pair + `let a=(3,1);pair(a[0]<x,y>(0))`, "(false, true)"},
		{`fn make()->fn<A,B>(A,B)->B{fn<X,Y>(x:X,y:Y)->Y{y}};make()<i64,Bool,>(42,true)`, "true"},
		{`fn make()->fn<A>(A)->A{fn<X>(x:X)->X{x}};make()<Tuple<i64,Bool>>((42,true))`, "(42, true)"},
	} {
		checkValue(t, tc.src, tc.want)
		formatted, d := formatter.Format("list.mk", tc.src)
		if len(d) != 0 {
			t.Fatal(d)
		}
		checkValue(t, formatted, tc.want)
		if next, d := formatter.Format("list.mk", formatted); len(d) != 0 || next != formatted {
			t.Fatalf("unstable: %q -> %q: %v", formatted, next, d)
		}
	}
}

func TestComputedCallableEffects(t *testing.T) {
	const source = `fn make()->fn<T>(T)->T{print("callee");fn<U>(x:U)->U{x}}
fn arg(){print("arg");42}
make()<i64>(arg())`
	got := compareChecked(t, source)
	if got.Value == nil || got.Value.Inspect != "42" {
		t.Fatal(got.Diagnostics)
	}
	if got.Stdout != "callee\narg\n" {
		t.Fatal(got.Stdout)
	}
	for _, tc := range []struct{ expr, hint string }{
		{`id <i64>(1)`, "space before '<'"},
		{`let a=[id];a[0]<i64>(42)`, "handle None"},
		{`let a=(id,id);a[0]<String>(42)`, "cannot assign"},
		{`[1,2][::2]`, "slice steps"},
	} {
		got := compareChecked(t, `fn id<T>(x:T)->T{x};print(0);`+tc.expr)
		if len(got.Diagnostics) == 0 || !strings.Contains(got.Diagnostics[0].Message, tc.hint) {
			t.Errorf("%s: %v", tc.expr, got.Diagnostics)
		}
		if got.Stdout != "" {
			t.Errorf("executed invalid program: %q", got.Stdout)
		}
	}
}
