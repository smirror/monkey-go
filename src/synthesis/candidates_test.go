package synthesis

import (
	"slices"
	"strings"
	"testing"

	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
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
		{`enum E{Both(Bool,i64),One(i64),Zero,Other,Three(i64,i64,i64)};fn f(n:i64,b:Bool)->E{?body}`, []string{"E.Zero", "E.Other", "E.One(n)", "E.Both(b, n)"}},
		{`fn f(x:Bool)->Bool{?body};let n:i64=true`, nil},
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
	want := []string{
		"amount", "balance",
		"amount + amount", "amount - amount", "amount * amount",
		"amount + balance", "amount - balance", "amount * balance",
		"balance + amount", "balance - amount", "balance * amount",
		"balance + balance", "balance - balance", "balance * balance",
	}
	for _, limit := range []int{0, 2, len(want), 32} {
		got := find(t, src, limit)
		if got.Truncated != (limit < len(want)) || !slices.Equal(got.Expressions, want[:min(limit, len(want))]) {
			t.Errorf("limit %d: %+v", limit, got)
		}
	}
}

func TestCandidateHardLimits(t *testing.T) {
	names := strings.Fields("a b c d e f g h i j k l m n o p q r s t u v w x y")
	for _, n := range []int{24, 25} {
		src := `fn choose(` + strings.Join(names[:n], ":Bool,") + `:Bool)->Bool{?body}`
		got := find(t, src, 100)
		if got.Truncated != (n > 24) || !slices.Equal(got.Expressions, names[:24]) {
			t.Errorf("%d locals: %+v", n, got)
		}
	}
	got := find(t, `fn f(a:i64,b:i64,c:i64,d:i64)->i64{?body}`, 100)
	if !got.Truncated || len(got.Expressions) != 32 {
		t.Fatalf("result cap: %+v", got)
	}
}

func TestRejectedTrialsConsumeBudget(t *testing.T) {
	// Eight locals give exactly 64 pairs; nine leave unvisited pairs.
	for _, extra := range []string{"", ",i:Bool"} {
		src := `enum E{Pair(Bool,Bool)};fn pair(a:Bool,b:Bool,c:Bool,d:Bool,e:Bool,f:Bool,g:Bool,h:Bool` + extra + `)->E{?body};let n:i64=true`
		r := engine.AnalyzeTypes("h", src)
		calls := 0
		got := Candidates(r, r.Holes[0], 32, func(s string) *typecheck.Result {
			calls++
			return engine.AnalyzeTypes("h", s)
		})
		if calls != 64 || got.Truncated != (extra != "") {
			t.Errorf("%s: %d checks, %+v", src, calls, got)
		}
		if len(got.Expressions) != 0 {
			t.Fatal(got)
		}
	}
}

func TestReplaceDirectOccurrence(t *testing.T) {
	const src = `fn f(x:i64)->i64{2 * ?body}`
	h := engine.AnalyzeTypes("h", src).Holes[0]
	if got, ok := Replace(src, h, "x + x"); !ok || got != `fn f(x:i64)->i64{2 * (x + x)}` {
		t.Fatal(got)
	}
	if _, ok := Replace(src+" ", h, "x"); ok {
		t.Fatal("stale source accepted")
	}
	for _, offsets := range [][2]int{{-1, 2}, {0, len(src) + 1}, {3, 2}, {0, 5}} {
		h.Span.Start.Offset, h.Span.End.Offset = offsets[0], offsets[1]
		if _, ok := Replace(src, h, "x"); ok {
			t.Errorf("accepted invalid span %v", offsets)
		}
	}
}

func TestMissingBindingAnalysis(t *testing.T) {
	r := engine.AnalyzeTypes("h", `fn f(x:Bool)->Bool{?body}`)
	h := r.Holes[0]
	clear(r.Analysis.Bindings)
	for _, incomplete := range []*typecheck.Result{r, {Holes: r.Holes}} {
		got := Candidates(incomplete, h, 1, func(string) *typecheck.Result {
			t.Fatal("checked a term without a resolved binding")
			return nil
		})
		if got.Truncated || len(got.Expressions) != 0 {
			t.Fatal(got)
		}
	}
}

func TestFreshAnalysisForEachTerm(t *testing.T) {
	const src = `fn f(x:Bool,y:Bool)->Bool{?body};let z:Bool=?other`
	r := engine.AnalyzeTypes("h", src)
	calls := 0
	got := Candidates(r, r.Holes[0], 10, func(s string) *typecheck.Result {
		calls++
		trial := engine.AnalyzeTypes("h", s)
		if calls == 1 {
			// A matching diagnostic count alone must not admit an error.
			trial.Diagnostics[0].Message = "unrelated type error"
		}
		return trial
	})
	if calls != 2 || !slices.Equal(got.Expressions, []string{"y"}) {
		t.Fatal(got, calls)
	}
	if r.Next != nil || len(r.Holes) != 2 {
		t.Fatal("trial modified original analysis")
	}
}
