package verify

import (
	"context"
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/conformance"
	"monkey-go/src/engine"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func modelGet(n *ast.CallExpression) (string, error) {
	field, ok := n.Function.(*ast.FieldExpression)
	if !ok || field.Name.Literal != "get" {
		return "", fmt.Errorf("expected array.get")
	}
	if len(n.Arguments) != 1 {
		return "", fmt.Errorf("expected a single index")
	}
	array, ok := field.Left.(*ast.ArrayLiteral)
	if !ok {
		return "", fmt.Errorf("expected an array literal")
	}
	var values []string
	for _, element := range array.Elements {
		lit, ok := element.(*ast.IntegerLiteral)
		if !ok {
			return "", fmt.Errorf("expected i64 constants in array")
		}
		values = append(values, strconv.FormatInt(lit.Value, 10))
	}
	return modelChildren(".bin .get (.array ["+strings.Join(values, ", ")+"])", n.Arguments[0])
}

func modelGetOperand(arg uint32) (string, error) {
	operand, _, ok := bytecode.CollectionMemberOperand("get")
	if ok && arg == operand {
		return ".binary .get", nil
	}
	return "", fmt.Errorf("unsupported collection member %d", arg)
}

type lookupCase struct{ name, body string }

func (c lookupCase) source(x int64) string {
	return fmt.Sprintf("fn f(x:i64)->Option[i64]{%s}; f(%d)\n", c.body, x)
}

const lookupBody = "[10,0,30].get(x)"

var lookupCases = []lookupCase{
	{"lookup", lookupBody},
	{"empty", "[].get(x)"},
	{"indexOverflow", "[10,0,30].get(x+1)"},
	{"indexDivision", "[10,0,30].get(1/x)"},
	{"skipLookup", "if x == 0 { [0].get(x) } else { [30].get(1/x) }"},
}

func lookupInputs() []int64 {
	return append(conformance.ScalarInputs(), -4, -3, -2, 2, 3)
}

func TestLeanRejectsMultipleIndices(t *testing.T) {
	operand, ok := bytecode.MemberCallOperand("get", 3)
	if !ok {
		t.Fatal("missing multi-index get")
	}
	if _, err := modelGetOperand(operand); err == nil {
		t.Fatal("admitted multi-index get")
	}
}

func TestLookupResults(t *testing.T) {
	valid := map[int64]string{-3: "some:10", -2: "some:0", -1: "some:30", 0: "some:10", 1: "some:0", 2: "some:30"}
	for _, x := range lookupInputs() {
		want := valid[x]
		if want == "" {
			want = "none"
		}
		_, got := scalarProgram(t, lookupCases[0].source(x))
		if got.result != want {
			t.Fatalf("index %d: got %+v, want %s", x, got, want)
		}
	}
}

// Enumerate both legal indices instead of normalizing a negative offset.
const lookupSpec = `fn exact(x:i64,r:Option[i64])->Bool {
 if x == 0 || x == -3 { r == some(10) }
 else { if x == 1 || x == -2 { r == some(0) }
 else { if x == 2 || x == -1 { r == some(30) }
 else { r == none() } } }
}`

var lookupSpecs = []struct{ name, body, witness string }{
	{"lookup", lookupBody, ""},
	{"dropZero", "if x == 1 { [].get(x) } else { " + lookupBody + " }", "1"},
	{"upperBound", "if x == 3 { [0].get(0) } else { " + lookupBody + " }", "3"},
	{"rareLookup", "if x == 31415926 { [10].get(0) } else { " + lookupBody + " }", "31415926"},
}

func TestLookupCounterexamples(t *testing.T) {
	for _, tc := range lookupSpecs[1:] {
		x, err := strconv.ParseInt(tc.witness, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		_, good := scalarProgram(t, lookupCases[0].source(x))
		_, bad := scalarProgram(t, lookupCase{tc.name, tc.body}.source(x))
		if good == bad {
			t.Fatalf("%s: witness %d does not distinguish the programs", tc.name, x)
		}
	}
}

func TestLookupSpec(t *testing.T) {
	for _, tc := range lookupSpecs {
		t.Run(tc.name, func(t *testing.T) {
			source := lookupCase{tc.name, tc.body}.source(0) + lookupSpec
			artifact(t, "lookup.mk", source)
			checked := engine.AnalyzeTypes("lookup.mk", source)
			if !acceptedUnit(checked) {
				t.Fatal(checked.Diagnostics)
			}
			q, err := Build(checked, Options{Function: "f", Ensures: "exact"})
			if err != nil {
				t.Fatal(err)
			}
			artifact(t, "lookup.smt2", q.Script())
			checkLookup(t, q, tc.witness)
		})
	}
}

func checkLookup(t *testing.T, q Query, witness string) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil {
		if os.Getenv("MONKEY_REQUIRE_Z3") == "1" {
			t.Fatal(err)
		}
		t.Skip("requires Z3")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	result, err := Solve(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	artifact(t, "result.txt", string(result.Status)+"\n"+result.Counterexample+"\n")
	want := Result{Status: Verified}
	if witness != "" {
		want = Result{Status: Failed, Counterexample: "((p0 " + witness + "))"}
	}
	if result != want {
		t.Fatalf("got %+v, want %+v", result, want)
	}
}
