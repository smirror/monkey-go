package verify_test

import (
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
	"time"
)

const inductionLoop = `
fn f(n:i64)->i64 requires { n >= 0 } ensures(r) { r == n } {
    let mut i = 0
    while i < n { i += 1; }
    i
}
fn inv(n:i64, i:i64) { i >= 0 && i <= n }
fn left(n:i64, i:i64) { n - i }
`

const inductionRecursion = `
fn f(n:u64)->u64 ensures(r) { r == n } {
    if n == 0 { 0 } else { 1 + f(n - 1) }
}
fn left(n:u64) { n }
`

func induct(t *testing.T, source string, opts verify.Options, inv string) verify.Query {
	t.Helper()
	checked := engine.AnalyzeTypes("induction.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	q, err := verify.BuildInduction(checked, opts, verify.Induction{Invariant: inv, Decreases: "left"})
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestInductionBeyondBoundsZ3(t *testing.T) {
	for _, tc := range []struct {
		name, src, inv, witness string
		bounded                 verify.Options
	}{
		{"while", inductionLoop, "inv", "head.i", verify.Options{Function: "f", MaxLoopIterations: 32}},
		{"recursive", inductionRecursion, "", "call.0", verify.Options{Function: "f", MaxRecursionDepth: 32}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := induct(t, tc.src, verify.Options{Function: "f"}, tc.inv)
			if len(q.Inputs) != 2 || q.Inputs[1].Name != tc.witness {
				t.Fatal(q.Inputs)
			}
			checkQuery(t, q, verify.Verified)
			// The induction query covers every input. For the bounded comparison
			// give Z3 concrete inputs on either side of the cutoff instead of
			// searching the entire domain of a 32-step unfolding.
			bounded := build(t, tc.src, tc.bounded)
			inside := bounded
			inside.SMTLIB += "(assert (= p0 31))\n"
			checkQuery(t, inside, verify.Verified)
			bounded.SMTLIB += "(assert (= p0 33))\n"
			checkQuery(t, bounded, verify.Failed)
		})
	}
}

// Only the changed branch violates the induction step. Its argument is a
// real counterexample as well, unlike a general arbitrary-head witness.
func TestInductionReplayZ3(t *testing.T) {
	source := strings.Replace(inductionRecursion, "n == 0", "n == 0 || n == 12345", 1)
	q := induct(t, source, verify.Options{Function: "f"}, "")
	checkQuery(t, q, verify.Failed)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	got, err := verify.Solve(ctx, q)
	if err != nil || !strings.Contains(got.Counterexample, "(p0 12345)") {
		t.Fatalf("missing witness: %+v, %v", got, err)
	}
	run := engine.NewSession(engine.Options{Typed: true}).Execute("replay.mk", source+"; let x:u64=12345; f(x)")
	if len(run.Diagnostics) != 0 {
		t.Fatal(run.Diagnostics)
	}
	if run.Value == nil || run.Value.Inspect() != "0" {
		t.Fatalf("expected f(12345) == 0, got %+v", run)
	}
}

func TestInductionWhileZ3(t *testing.T) {
	const twoCells = `
fn f(n:u64)->Bool {
    let start = n
    let mut i = start
    let mut j = n - n
    while i > 0 { i -= 1; j += 1; }
    return j == start
}
fn inv(n:u64,i:u64,j:u64){ i <= n && j == n-i }
fn left(n:u64,i:u64,j:u64){ i }`
	checkQuery(t, induct(t, twoCells, verify.Options{Function: "f", Prove: true}, "inv"), verify.Verified)
	for _, tc := range []struct{ name, from, to string }{
		{"initialization", "i = 0", "i = -1"},
		{"unsafe initialization", "i = 0", "i = 0 / n"},
		{"preservation", "i += 1", "if i == 1000000 { i = -1; } else { i += 1; }"},
		{"unsafe guard", "i < n", "i < n && 1 / (n - i - 1) == 0"},
		{"body overflow", "i += 1", "let x = n + 1; i += 1"},
		{"unsafe invariant", "i >= 0", "1 / (i - 1) <= 1 && i >= 0"},
		{"exit", "r == n", "r == 0"},
		{"premature exit", "i < n", "i < n && i != 3"},
		{"unsafe suffix", "\n    i\n", "\n    i / (i - n)\n"},
		{"no progress", "i += 1", "i += 0"},
		{"rank constant", "n - i", "n"},
		{"rank negative", "n - i", "0 - i"},
		{"rank overflow", "n - i", "n - i + 1"},
		{"unsafe requires", "n >= 0", "1 / n > 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(inductionLoop, tc.from, tc.to, 1)
			checkQuery(t, induct(t, src, verify.Options{Function: "f"}, "inv"), verify.Failed)
		})
	}
}

func TestInductionRecursionZ3(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"base", "{ 0 }", "{ 1 }"},
		{"step", "1 + f", "0 + f"},
		{"post overflow", "r == n", "r + 1 > n"},
		{"same argument", "n - 1", "n"},
		{"unsafe argument", "n - 1", "n - 2"},
		{"unsafe after call", "1 + f", "2 + f"},
		{"child outside domain", "ensures", "requires { n > 0 } ensures"},
		{"constant rank", "{ n }", "{ 0 }"},
		{"unsafe rank", "{ n }", "{ n + 1 }"},
		{"inconsistent contract", "r == n", "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(inductionRecursion, tc.from, tc.to, 1)
			checkQuery(t, induct(t, src, verify.Options{Function: "f"}, ""), verify.Failed)
		})
	}
	for _, tc := range []struct {
		name, src string
		opts      verify.Options
		want      verify.Status
	}{
		{"no circular assumption", `fn f(n:u8)->u8 ensures(r){false}{f(n)}; fn left(n:u8){n}`, verify.Options{Function: "f"}, verify.Failed},
		{"safety only", `fn f(n:u8)->u8 {if n==0 {0} else {f(n-1)}}; fn left(n:u8){n}`, verify.Options{Function: "f"}, verify.Verified},
		{"weak summary", `fn f(n:u8)->u8 {if n==0 {0} else {1+f(n-1)}}; fn left(n:u8){n}`, verify.Options{Function: "f"}, verify.Failed},
		{"negative rank", `fn f(n:i64)->i64 {if n>0 {f(n-1)} else {0}}; fn left(n:i64){n}`, verify.Options{Function: "f"}, verify.Failed},
		{"external clauses", `fn f(n:i64)->i64 {if n>0 {f(n-1)} else {0}}; fn left(n:i64){n}; fn pre(n:i64){n>=0}; fn zero(n:i64,r:i64){r==0}`, verify.Options{Function: "f", Requires: "pre", Ensures: "zero"}, verify.Verified},
		{"ascending input", `fn f(n:u8)->u8 ensures(r){r==255} {if n==255 {n} else {f(n+1)}}; fn left(n:u8){255-n}`, verify.Options{Function: "f"}, verify.Verified},
		{"short circuit", `fn f(n:u8)->Bool {n==0 || f(n-1)}; fn left(n:u8){n}`, verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"two calls", `fn f(n:u8)->Bool {n<2 || (f(n-1) && f(n-2))}; fn left(n:u8){n}`, verify.Options{Function: "f", Prove: true}, verify.Verified},
		{"second edge", `fn f(n:u8)->Bool {n<2 || (f(n-1) && f(n))}; fn left(n:u8){n}`, verify.Options{Function: "f", Prove: true}, verify.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) { checkQuery(t, induct(t, tc.src, tc.opts, ""), tc.want) })
	}
}

func TestInductionRejectsUnsupported(t *testing.T) {
	loop := verify.Induction{Invariant: "inv", Decreases: "left"}
	rec := verify.Induction{Decreases: "left"}
	opts := verify.Options{Function: "f"}
	if _, err := verify.BuildInduction(nil, opts, rec); err == nil {
		t.Fatal("accepted missing type analysis")
	}
	for _, tc := range []struct {
		name, src string
		opts      verify.Options
		proof     verify.Induction
	}{
		{"missing invariant", inductionLoop, opts, rec},
		{"missing measure", inductionRecursion, opts, verify.Induction{}},
		{"Bool measure", inductionLoop, opts, verify.Induction{Invariant: "inv", Decreases: "inv"}},
		{"wrong arity", strings.Replace(inductionLoop, "left(n:i64, i:i64) { n - i }", "left(n:i64) { n }", 1), opts, loop},
		{"non predicate", inductionLoop, opts, verify.Induction{Invariant: "left", Decreases: "left"}},
		{"loop bound", inductionLoop, verify.Options{Function: "f", MaxLoopIterations: 1}, loop},
		{"recursion bound", inductionRecursion, verify.Options{Function: "f", MaxRecursionDepth: 2}, rec},
		{"nested loop", strings.Replace(inductionLoop, "i += 1", "while false { i += 1; }", 1), opts, loop},
		{"escaping control", strings.Replace(inductionLoop, "i += 1", "break", 1), opts, loop},
		{"recursive measure", inductionRecursion, opts, verify.Induction{Decreases: "f"}},
		{"circular specification", strings.Replace(inductionRecursion, " ensures(r) { r == n }", "", 1) + `;fn post(n:u64,r:u64){f(n)==r}`, verify.Options{Function: "f", Ensures: "post"}, rec},
		{"no self call", `fn f(n:u8){n}; fn left(n:u8){n}`, opts, rec},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checked := engine.AnalyzeTypes("induction.mk", tc.src)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			if _, err := verify.BuildInduction(checked, tc.opts, tc.proof); err == nil {
				t.Fatal("accepted unsupported proof")
			}
		})
	}
}
