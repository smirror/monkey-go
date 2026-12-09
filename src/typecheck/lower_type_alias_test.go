package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestAliasLoweringProducesUnitWithoutChangingCheckedAST(t *testing.T) {
	checked := engine.AnalyzeTypes("alias.mk", "alias Id=i64; let x:Id=1")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	stmt := program.Statements[0].(*ast.ExpressionStatement)
	if _, ok := stmt.Expression.(*ast.UnitLiteral); !ok {
		t.Fatal("alias retained a runtime declaration")
	}
	if _, ok := checked.Analysis.Program.Statements[0].(*ast.TypeAliasStatement); !ok {
		t.Fatal("checked AST was modified")
	}
	if stmt.Span() != checked.Analysis.Program.Statements[0].Span() {
		t.Fatal("alias lowering lost source span")
	}
}
