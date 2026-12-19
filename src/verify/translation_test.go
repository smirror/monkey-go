package verify

import (
	"context"
	"fmt"
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/conformance"
	"monkey-go/src/engine"
	"monkey-go/src/jit"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Only overflow can fail in this source fragment. Keep the native error
// class separate from all successful i64 results, including zero.
const observation = `(set-logic ALL)
(declare-datatypes () ((Outcome (ok (value Int)) (fault (kind Int)))))
(define-fun wrapped ((n Int)) Int
  (- (mod (+ n 9223372036854775808) 18446744073709551616) 9223372036854775808))
(define-fun overflow ((n Int)) Bool (distinct (wrapped n) n))
`

func artifact(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.ArtifactDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testCommand(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %s: %v", cmd, out, err)
	}
	return string(out)
}

func lowerFixture(t *testing.T, name, body string) (*typecheck.Result, string) {
	t.Helper()
	source := conformance.ScalarCase{Body: body}.Source(0)
	artifact(t, name+".mk", source)
	checked := engine.AnalyzeTypes(name+".mk", source)
	if !acceptedUnit(checked) {
		t.Fatal(checked.Diagnostics)
	}
	ir, err := jit.Lower(checked)
	if err != nil {
		t.Fatal(err)
	}
	path := artifact(t, name+".ll", ir)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	norm := testCommand(t, exec.CommandContext(ctx, "opt", "-S", "-passes=mem2reg", path, "-o", "-"))
	artifact(t, name+".promoted.ll", norm)
	return checked, norm
}

func scalarSignature(f function) bool {
	params := f.typ.Parameters()
	if len(params) != 1 || f.node.Parameters[0].Value != "x" {
		return false
	}
	return types.Equal(params[0].Type, types.I64) && types.Equal(f.typ.Arguments()[0], types.I64)
}

func translationQuery(checked *typecheck.Result, ir string) (Query, error) {
	e := &encoder{proofUnit: newProofUnit(checked), active: make(map[*ast.FunctionLiteral]int), budget: 4096}
	target, err := e.lookup("f")
	if err != nil {
		return Query{}, err
	}
	if _, err := modelExpression(target.node.Body); err != nil {
		return Query{}, err
	}
	args, inputs, err := e.declareInputs(target)
	if err != nil {
		return Query{}, err
	}
	if !scalarSignature(target) {
		return Query{}, fmt.Errorf("expected f(x:i64) -> i64")
	}
	body, err := e.apply(target, args)
	if err != nil {
		return Query{}, err
	}
	expected := app("ite", body.safe, app("ok", body.value), "(fault 101)")
	actual, err := e.llvmOutcome(ir)
	if err != nil {
		return Query{}, err
	}
	fmt.Fprintf(&e.out, "(assert (distinct %s %s))\n", expected, actual)
	return Query{SMTLIB: observation + e.out.String(), Inputs: inputs}, nil
}

func solveTranslation(t *testing.T, checked *typecheck.Result, ir string) Result {
	t.Helper()
	query, err := translationQuery(checked, ir)
	if err != nil {
		t.Fatal(err)
	}
	artifact(t, "compare.smt2", query.Script())
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	result, err := Solve(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	artifact(t, "result.txt", string(result.Status)+"\n"+result.Counterexample+"\n")
	return result
}

func TestScalarTranslation(t *testing.T) {
	if os.Getenv("MONKEY_TEST_TRANSLATION") != "1" {
		t.Skip("requires LLVM opt and Z3")
	}
	for _, example := range conformance.ScalarCases() {
		t.Run(example.Name, func(t *testing.T) {
			checked, ir := lowerFixture(t, "source", example.Body)
			if r := solveTranslation(t, checked, ir); r.Status != Verified {
				t.Fatalf("%+v", r)
			}
		})
	}
}

var overflowBranch = regexp.MustCompile(`br i1 %ov[0-9]+, label %faultov`)

type mutation struct {
	name, body, replacement string
	witness                 int64
	wantMutant              string
}

func (m mutation) change(t *testing.T, ir string) string {
	t.Helper()
	switch m.name {
	case "lostGuard":
		return overflowBranch.ReplaceAllString(ir, "br i1 false, label %faultov")
	case "wrongFault":
		return strings.Replace(ir, "call void @fault(i32 101,", "call void @fault(i32 102,", 1)
	default:
		_, bad := lowerFixture(t, "replacement", m.replacement)
		return bad
	}
}

func TestTranslationMutations(t *testing.T) {
	if os.Getenv("MONKEY_TEST_TRANSLATION") != "1" {
		t.Skip("requires LLVM, cc and Z3")
	}
	for _, tc := range []mutation{
		{"lostGuard", "x + 1", "", math.MaxInt64, "i64:-9223372036854775808"},
		{"lostEvaluation", "(x + 1) * 0", "0", math.MaxInt64, "i64:0"},
		{"eager", "if false { x + 1 } else { 0 }", "x + 1; 0", math.MaxInt64, "overflow"},
		{"wrongValue", "if x == 31415926 { x + 1 } else { x }", "x", 31415926, "i64:31415926"},
		{"wrongFault", "x + 1", "", math.MaxInt64, "division by zero"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checked, ir := lowerFixture(t, "source", tc.body)
			bad := tc.change(t, ir)
			artifact(t, "mutant.ll", bad)
			r := solveTranslation(t, checked, bad)
			want := "((p0 " + strconv.FormatInt(tc.witness, 10) + "))"
			if r.Status != Failed || r.Counterexample != want {
				t.Fatalf("expected %s, got %+v", want, r)
			}
			t.Logf("counterexample %s", r.Counterexample)
			tc.replay(t, ir, bad)
		})
	}
}

func TestTranslationRejectsUnsupportedSource(t *testing.T) {
	const ir = "define i64 @fn0(i64 %arg0) {\nentry:\n  ret i64 %arg0\n}"
	for _, source := range []string{
		"fn f(x:i64)->i64 { 1 / x }",
		"fn f(x:i64)->Bool { x < 1 }",
		"fn f(x:u64)->u64 { x }",
		"fn f(x:i64,y:i64)->i64 { x }",
	} {
		checked := engine.AnalyzeTypes("unsupported.mk", source)
		if !acceptedUnit(checked) {
			t.Fatal(checked.Diagnostics)
		}
		if _, err := translationQuery(checked, ir); err == nil {
			t.Errorf("unexpectedly modeled %s", source)
		}
	}
}
