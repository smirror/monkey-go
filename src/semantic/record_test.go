package semantic_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestRecordNamesAreNotValueReferences(t *testing.T) {
	result := accepted(t, "struct P{x:i64}; let n=42; let p=P{x:n}; p.x", nil)
	record := result.Program.Statements[2].(*ast.LetStatement).Value.(*ast.RecordLiteral)
	value := record.Fields[0].Value.(*ast.Identifier)
	if result.References[value].Binding != declarationAt(t, result, 1).ID {
		t.Fatal("field initializer not resolved")
	}
	field := expressionAt(result, 3).(*ast.FieldExpression)
	if result.References[field.Left.(*ast.Identifier)].Binding != declarationAt(t, result, 2).ID {
		t.Fatal("field receiver not resolved")
	}
}
