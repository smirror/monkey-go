package typecheck_test

import (
	"monkey-go/ast"
	"monkey-go/engine"
	"monkey-go/semantic"
	"monkey-go/typecheck"
	"monkey-go/types"
	"testing"
)

func TestLowerInterpreterKeepsCheckedSource(t *testing.T) {
	checked := engine.AnalyzeTypes("lower.mk", "let f = fn(lazy x: f64) -> f64 { x }; let n: f64 = f(42); n")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	before := checked.Analysis.Program.String()
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	if before != checked.Analysis.Program.String() {
		t.Fatal("original checked AST changed")
	}
	if before == program.String() {
		t.Fatal("annotations were not erased")
	}
	decl := program.Statements[1].(*ast.LetStatement)
	original := checked.Analysis.Program.Statements[1].(*ast.LetStatement)
	assertLoweredLiteral(t, decl, original)
	id := checked.Analysis.Declarations[original.Name]
	if decl.ResolvedBinding != uint64(id) {
		t.Fatal("lowering lost declaration identity")
	}
}

func assertLoweredLiteral(t *testing.T, lowered, original *ast.LetStatement) {
	t.Helper()
	literal := lowered.Value.(*ast.CallExpression).Arguments[0].(*ast.FloatLiteral)
	if literal.Value != 42 {
		t.Fatal("literal fitting changed numeric value")
	}
	originalLiteral := original.Value.(*ast.CallExpression).Arguments[0]
	if literal.Span() != originalLiteral.Span() {
		t.Fatal("lowering lost source location")
	}
	if lowered.Name.Annotation != nil {
		t.Fatal("binding annotation survived lowering")
	}
}

func TestLowerInterpreterRefusesUnsuccessfulAnalysis(t *testing.T) {
	ok := engine.AnalyzeTypes("lower.mk", "1")
	for _, result := range []*typecheck.Result{
		nil, {},
		engine.AnalyzeTypes("bad.mk", "1 + true"),
		{Next: ok.Next}, {Next: ok.Next, Analysis: &semantic.Analysis{}},
		{Next: ok.Next, Analysis: ok.Analysis, Diagnostics: engine.AnalyzeTypes("bad.mk", "1 + true").Diagnostics},
	} {
		if _, err := typecheck.LowerInterpreter(result); err == nil {
			t.Fatal("lowered a rejected or incomplete analysis")
		}
	}
}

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
