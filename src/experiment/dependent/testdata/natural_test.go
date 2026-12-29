// Comparison fixture for #595 (a467cfd6), not syntax in the base revision.
// Run this file explicitly against that revision; see dependent-types.md.
package natural_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

// K is a caller choice, not computed from N and M. The shape guard on the
// returned record is the only check of that choice against the actual sum.
const natural = `struct Vec<const N> { data: Array<i64> shape(N) }
fn join<const N, const M, const K>(x:Vec<N>, y:Vec<M>) -> Vec<K> {
    let mut out = x.data;
    for item in y.data { out = out.push(item); };
    Vec<K> { data: out }
}
fn positive<const N>(x:Vec<N>) -> Tuple<i64,Array<i64>> {
    let mut out: Array<i64> = [];
    for item in x.data { if item > 0 { out = out.push(item); } };
    (out.len(), out)
}
let a = Vec<2> { data: [-1, 2] };
let b = Vec<2> { data: [0, 4] };
positive(join<2,2,4>(a,b))`

func TestNatural(t *testing.T) {
	for _, tc := range []struct {
		args, want    string
		staticFailure bool
	}{
		{"2,2,4", "(2, [2, 4])", false},
		{"2,2,3", "got [4], want [3]", false},
		{"1,2,3", "cannot assign", true},
	} {
		source := strings.Replace(natural, "2,2,4", tc.args, 1)
		d := engine.AnalyzeTypes("comparison.mk", source).Diagnostics
		if (len(d) != 0) != tc.staticFailure {
			t.Fatalf("%s: unexpected static diagnostics: %v", tc.args, d)
		}
		interp := engine.NewSession(engine.Options{Typed: true}).Execute("comparison.mk", source)
		machine := vmrepl.NewSession(vm.Options{}).Execute("comparison.mk", source)
		checkResult(t, interp, tc.want)
		checkResult(t, machine, tc.want)
	}
}

func checkResult(t *testing.T, result engine.Result, want string) {
	t.Helper()
	if len(result.Diagnostics) == 1 && strings.Contains(result.Diagnostics[0].Message, want) {
		return
	}
	if len(result.Diagnostics) != 0 || result.Value == nil {
		t.Fatalf("want %s, got %+v", want, result)
	}
	if result.Value.Inspect() != want {
		t.Fatalf("got %s, want %s", result.Value.Inspect(), want)
	}
}

func BenchmarkNatural(b *testing.B) {
	for b.Loop() {
		if d := engine.AnalyzeTypes("comparison.mk", natural).Diagnostics; len(d) != 0 {
			b.Fatal(d)
		}
	}
}
