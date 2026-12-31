package dependent

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Ordinary Monkey predicates, attached externally to the *same* erased loops.
// No inferred index or fact from the dependent checker enters either query.
const contracts = `
fn small(x:Array<i64>, y:Array<i64>) { x.len() <= 2 && y.len() <= 2 }
fn summed(x:Array<i64>, y:Array<i64>, r:Array<i64>) { r.len() == x.len() + y.len() }
fn short(x:Array<i64>) { x.len() <= 4 }
fn packed(x:Array<i64>, r:Tuple<i64,Array<i64>>) { r[0] == r[1].len() && r[0] <= x.len() }
`

var appendQuery = verify.Options{Function: "f0", Requires: "small", Ensures: "summed", MaxLoopIterations: 2}
var filterQuery = verify.Options{Function: "f1", Requires: "short", Ensures: "packed", MaxLoopIterations: 4}

func queries(t testing.TB, source string, options ...verify.Options) []verify.Query {
	t.Helper()
	checked := engine.AnalyzeTypes("comparison.mk", contracts+source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	var out []verify.Query
	for _, opt := range options {
		q, err := verify.Build(checked, opt)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, q)
	}
	return out
}

func solve(t testing.TB, q verify.Query, want verify.Status) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r, err := verify.Solve(ctx, q)
	if err != nil || r.Status != want {
		t.Fatalf("got %+v, %v, want %s", r, err, want)
	}
}

func TestRefinement(t *testing.T) {
	defs, main := workload(Literal{-1, 2}, Literal{0, 4})
	source := erase(t, defs, main)
	cutoff := appendQuery
	cutoff.MaxLoopIterations = 1
	for _, tc := range []struct {
		name, source string
		opts         verify.Options
		want         verify.Status
	}{
		{"append", source, appendQuery, verify.Verified},
		{"filter", source, filterQuery, verify.Verified},
		{"discard element", strings.Replace(source, "v2.push(item)", "v2", 1), appendQuery, verify.Failed},
		{"wrong witness", strings.Replace(source, "v1.len()", "v0.len()", 1), filterQuery, verify.Failed},
		{"insufficient bound", source, cutoff, verify.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := queries(t, tc.source, tc.opts)[0]
			if _, err := exec.LookPath("z3"); err != nil && os.Getenv("MONKEY_REQUIRE_Z3") != "1" {
				t.Skip("optional Z3 executable not installed")
			}
			solve(t, q, tc.want)
		})
	}
}
