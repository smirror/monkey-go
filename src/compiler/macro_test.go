package compiler_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"reflect"
	"testing"
)

func TestSameExpansionProducesStableMacroSites(t *testing.T) {
	checked := engine.AnalyzeTypes("macro.mk", `macro inner(x){x+1};macro outer(x){inner(x)};outer(41)`)
	a, x := compiler.Compile(checked)
	b, y := compiler.Compile(checked)
	if len(x)+len(y) != 0 {
		t.Fatal(x, y)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("non-deterministic macro expansion")
	}
	sites := a.MacroSites
	if len(sites) != 2 {
		t.Fatal(sites)
	}
	if sites[0].Frame.Name != "outer" || sites[1].Frame.Name != "inner" {
		t.Fatal(sites)
	}
	if sites[0].Start != sites[1].Start || sites[0].End != sites[1].End {
		t.Fatal(sites)
	}
}

func TestMissingMacroCallSite(t *testing.T) {
	checked := engine.AnalyzeTypes("macro.mk", `macro pass(x){x};pass(42)`)
	expansion := checked.Analysis.Program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	expansion.Call = nil
	if _, ds := compiler.Compile(checked); len(ds) != 1 || ds[0].Message != "missing macro call site" {
		t.Fatal(ds)
	}
}
