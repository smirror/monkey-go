package conformance

import (
	"strings"
	"testing"
)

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
