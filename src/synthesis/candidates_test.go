package synthesis

import (
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"reflect"
	"slices"
	"testing"
)

func find(t *testing.T, src string, limit int) Search {
	t.Helper()
	r := engine.AnalyzeTypes("hole.mk", src)
	if len(r.Holes) != 1 {
		t.Fatalf("%s: %v", src, r.Diagnostics)
	}
	return Candidates(r, r.Holes[0], limit, func(s string) *typecheck.Result { return engine.AnalyzeTypes("hole.mk", s) })
}

func TestBoundedCandidates(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{`fn id<T>(x:T,y:Bool)->T{?body}`, []string{"x"}},
		{`fn f(lazy x:i64)->i64{?body}`, nil},
		{`fn f(x:String)->Bool{?body}`, nil},
		{`fn side(){print(1);1};fn f()->i64{?body}`, nil},
		{`fn f(x:Bool)->Bool{let y=x;?body}`, []string{"x", "y"}},
		{`fn f(x:Bool)->Bool{let x=1;?body}`, nil},
		{`enum E{Zero,One(i64),Both(Bool,i64)};fn f(n:i64,b:Bool)->E{?body}`, []string{"E.Zero", "E.One(n)", "E.Both(b, n)"}},
		{`let x=?body`, nil},
	} {
		got := find(t, tc.src, 32)
		if got.Truncated || !slices.Equal(got.Expressions, tc.want) {
			t.Errorf("%s: %+v, want %v", tc.src, got, tc.want)
		}
	}
}
func TestCandidateBudgetAndOrder(t *testing.T) {
	const src = `fn withdraw(balance:u64, amount:u64)->u64{?body}`
	full := find(t, src, 32)
	if full.Truncated || !slices.Contains(full.Expressions, "balance - amount") || !slices.Contains(full.Expressions, "amount - balance") {
		t.Fatal(full)
	}
	if !reflect.DeepEqual(full, find(t, src, 32)) {
		t.Fatal("unstable search")
	}
	few := find(t, src, 2)
	if !few.Truncated || !slices.Equal(few.Expressions, []string{"amount", "balance"}) {
		t.Fatal(few)
	}
}
func TestFreshAnalysisForEachTerm(t *testing.T) {
	const src = `fn f(x:Bool,y:Bool)->Bool{?body}`
	r := engine.AnalyzeTypes("h", src)
	h := r.Holes[0]
	if _, ok := Replace(src+" ", h, "x"); ok {
		t.Fatal("stale source accepted")
	}
	calls := 0
	got := Candidates(r, h, 10, func(s string) *typecheck.Result {
		calls++
		if calls == 1 {
			s = `let n:i64=true`
		}
		return engine.AnalyzeTypes("h", s)
	})
	if calls != 2 || !slices.Equal(got.Expressions, []string{"y"}) || r.Next != nil || len(r.Holes) != 1 {
		t.Fatal(got, calls)
	}
}
