package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestIndependentTypeLoweringProducesUnitWithoutChangingCheckedAST(t *testing.T) {
	checked := engine.AnalyzeTypes("type.mk", "type Id i64; let x:Id=1")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	stmt := program.Statements[0].(*ast.ExpressionStatement)
	if _, ok := stmt.Expression.(*ast.UnitLiteral); !ok {
		t.Fatal("type retained a runtime declaration")
	}
	if _, ok := checked.Analysis.Program.Statements[0].(*ast.TypeStatement); !ok {
		t.Fatal("checked AST was modified")
	}
	if stmt.Span() != checked.Analysis.Program.Statements[0].Span() {
		t.Fatal("type lowering lost source span")
	}
}
