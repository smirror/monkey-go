package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"testing"
)

func TestCheckedRecordLoweringRetainsNominalLayout(t *testing.T) {
	checked := engine.AnalyzeTypes("record.mk", "struct P{x:f64}; P{x:42}")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	original := checked.Analysis.Program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.RecordLiteral)
	lowered := program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.RecordLiteral)
	if original.Layout != nil {
		t.Fatal("checked syntax changed")
	}
	if !types.Equal(lowered.Layout, checked.Analysis.Types[original.Type]) {
		t.Fatal("layout lost")
	}
	if _, ok := lowered.Fields[0].Value.(*ast.FloatLiteral); !ok {
		t.Fatal("numeric fitting lost")
	}
}
