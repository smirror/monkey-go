package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"testing"
)

func TestExecutedTypeStateKeepsOnlyInstalledNames(t *testing.T) {
	result := engine.AnalyzeTypes("state.mk", "let a: i64 = 1; let b: String = \"b\";")
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	decl := result.Analysis.Program.Statements[0].(*ast.LetStatement)
	actual := map[ast.Symbol]uint64{decl.Name.Symbol(): uint64(result.Analysis.Declarations[decl.Name])}
	state, err := result.Next.WithExecutedBindings(actual)
	if err != nil {
		t.Fatal(err)
	}
	typ, ok := state.Lookup("a")
	if !ok || !types.Equal(typ, types.I64) {
		t.Fatal("executed type lost")
	}
	if _, ok := state.Lookup("b"); ok {
		t.Fatal("unexecuted binding visible")
	}
	if _, ok := result.Next.Lookup("b"); !ok {
		t.Fatal("tentative snapshot was mutated")
	}
	actual[ast.Symbol{Name: "bad"}] = 0
	if _, err := result.Next.WithExecutedBindings(actual); err == nil {
		t.Fatal("unknown cell accepted")
	}
}
