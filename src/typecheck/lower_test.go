package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"reflect"
	"testing"
)

func TestLowerInterpreterKeepsCheckedSource(t *testing.T) {
	checked := engine.AnalyzeTypes("lower.mk", "let f = fn(lazy x: f64) -> f64 { x }; let n: f64 = f(42); n")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	before := checked.Analysis.Program.String()
	fn := checked.Analysis.Program.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	if got := checked.FunctionDisplay(fn); got != "fn(lazy x){\nx\n}" {
		t.Fatal(got)
	}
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

func TestLowerLocalCaptures(t *testing.T) {
	checked := engine.AnalyzeTypes("closures.mk", "let g=1;fn outer(x:i64){let y=2;fn(){fn(){y+g+x}}}")
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err, checked.Diagnostics)
	}
	var captures [][]ast.Symbol
	ast.Rewrite(program, func(n ast.Node) (ast.Node, bool) {
		if fn, ok := n.(*ast.FunctionLiteral); ok {
			captures = append(captures, fn.LocalCaptures)
		}
		return n, true
	})
	want := []ast.Symbol{{Name: "x"}, {Name: "y"}}
	if !reflect.DeepEqual(captures, [][]ast.Symbol{{}, want, want}) {
		t.Fatal(captures)
	}
	for fn := range checked.Analysis.Functions {
		if fn.LocalCaptures != nil {
			t.Fatal("lowering changed checked input")
		}
	}
}
