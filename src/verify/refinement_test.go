package verify_test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"monkey-go/src/engine"
	"monkey-go/src/verify"
)

const predicates = `fn Positive(x:i64)->Bool{x>0}
fn Percentage(x:i64)->Bool{x>=0 && x<=100}
fn consume(value:i64)->i64{value}
`

func refine(t *testing.T, body string, rule verify.Refinement) verify.Assessment {
	t.Helper()

	src := predicates + `fn entry(x:i64)->i64 ` + body
	r := engine.AnalyzeTypes("range.mk", src)
	if len(r.Diagnostics) != 0 {
		t.Fatal(src, r.Diagnostics)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	opts := verify.Options{Function: "entry", MaxLoopIterations: 2}
	return verify.AssessRefinements(ctx, r, opts, rule)
}

func requireRefinementSolver(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		t.Skip("needs z3")
	}
}

func TestRefinedArgument(t *testing.T) {
	requireRefinementSolver(t)
	rule := verify.Refinement{Function: "consume", Parameter: "value", Predicate: "Positive"}
	for _, body := range []string{`{consume(1)}`, `{if x>0{consume(x)}else{0}}`, `requires{x>0}{consume(x)}`, `{let mut y=x; y=1;consume(y)}`} {
		if got := refine(t, body, rule); got.Status != verify.Verified {
			t.Errorf("%s: %+v", body, got)
		}
	}
	for _, body := range []string{`{consume(0)}`, `{consume(x)}`, `{if x>=0{consume(x)}else{0}}`, `{let mut y=1;y=x;consume(y)}`, `{consume(1);consume(0)}`} {
		expectWitness(t, body, refine(t, body, rule))
	}
	got := refine(t, `requires{x>0 && x<0}{consume(x)}`, rule)
	if got.Status != verify.Inconsistent {
		t.Fatal(got)
	}
}

func expectWitness(t *testing.T, body string, got verify.Assessment) {
	t.Helper()
	if got.Status != verify.Failed || got.Counterexample == "" {
		t.Errorf("%s: missing counterexample: %+v", body, got)
	}
}

func TestRefinedResult(t *testing.T) {
	requireRefinementSolver(t)
	rule := verify.Refinement{Function: "entry", Predicate: "Percentage"}
	for _, src := range []string{`{0}`, `{100}`, `{if x>=0 && x<=100{x}else{0}}`} {
		if got := refine(t, src, rule); got.Status != verify.Verified {
			t.Errorf("%s: %+v", src, got)
		}
	}
	for _, src := range []string{`{-1}`, `{101}`, `{x}`, `{if x>100{return x};0}`} {
		expectWitness(t, src, refine(t, src, rule))
	}
}

func TestRefinementErrors(t *testing.T) {
	for _, rule := range []verify.Refinement{
		{Function: "absent", Predicate: "Positive"},
		{Function: "entry", Parameter: "missing", Predicate: "Positive"},
		{Function: "Positive", Predicate: "Positive"},
		{Function: "entry", Predicate: "missing"},
		{Function: "entry", Predicate: "consume"},
		{Function: "consume", Predicate: "Percentage"},
	} {
		got := refine(t, `{x}`, rule)
		if got.Status != verify.Unsupported {
			t.Errorf("%v: %v", rule, got)
		}
	}
}

func TestRefinedCombination(t *testing.T) {
	const src = predicates + `fn entry(x:i64)->i64 {if x>0 && x<=100{consume(x)}else{0}}`
	r := engine.AnalyzeTypes("combined.mk", src)
	opts := verify.Options{Function: "entry"}
	rules := []verify.Refinement{{Function: "consume", Parameter: "value", Predicate: "Positive"}, {Function: "entry", Predicate: "Percentage"}}
	t.Run("no solver", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if got := verify.AssessRefinements(t.Context(), r, opts, rules...); got.Status != verify.Unavailable {
			t.Fatal(got)
		}
	})
	t.Run("both rules", func(t *testing.T) {
		requireRefinementSolver(t)
		if got := verify.AssessRefinements(t.Context(), r, opts, rules...); got.Status != verify.Verified {
			t.Fatal(got)
		}
	})
}

func TestRefinementOptIn(t *testing.T) {
	r := engine.AnalyzeTypes("direct.mk", predicates+`fn entry(x:i64)->i64{consume(x)}`)
	opts := verify.Options{Function: "entry"}
	rule := verify.Refinement{Function: "entry", Parameter: "x", Predicate: "Positive"}
	if got := verify.AssessRefinements(t.Context(), r, opts); got.Status != verify.NoContract {
		t.Fatal(got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := verify.AssessRefinements(ctx, r, opts, rule); got.Status != verify.Timeout {
		t.Fatal(got)
	}
	t.Setenv("PATH", t.TempDir())
	if got := verify.AssessRefinements(t.Context(), r, opts, rule); got.Status != verify.Unavailable {
		t.Fatal(got)
	}
	if r.Next == nil || len(r.Diagnostics) > 0 {
		t.Fatal(r.Diagnostics)
	}
}
