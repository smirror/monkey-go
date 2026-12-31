package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestTypeMemberAndValueMemberUseSameSyntax(t *testing.T) {
	result := accepted(t, "enum E{A,B(i64)}; let v=E.A; E.B(42); let a=[1]; a.len()", nil)
	decl := result.Program.Statements[1].(*ast.LetStatement)
	field := decl.Value.(*ast.FieldExpression)
	if !result.TypeMembers[field] {
		t.Fatal("type member was not resolved")
	}
	if _, ok := result.References[field.Left.(*ast.Identifier)]; ok {
		t.Fatal("type name became a runtime reference")
	}
	call := expressionAt(result, 2).(*ast.CallExpression)
	if !result.TypeMembers[call.Function.(*ast.FieldExpression)] || result.Calls[call].Arguments[0].Mode != semantic.Eager {
		t.Fatal("variant constructor arguments are not eager")
	}
	valueCall := expressionAt(result, 4).(*ast.CallExpression)
	valueField := valueCall.Function.(*ast.FieldExpression)
	if result.TypeMembers[valueField] || result.References[valueField.Left.(*ast.Identifier)].Binding == 0 {
		t.Fatal("ordinary receiver was mistaken for a type")
	}
}

func TestAmbiguousDotQualifierRejected(t *testing.T) {
	assertDiagnostic(t, "enum E{A}; let E=42; E.A", "ambiguous member qualifier E")
	assertDiagnostic(t, "enum E{A}; let mut E=42; E.A=1", "ambiguous member qualifier E")
	assertDiagnostic(t, "enum E{A}; E.A=1", "cannot assign to type member E.A")
	assertDiagnostic(t, "let String=[1]; String.len()", "ambiguous member qualifier String")
	assertDiagnostic(t, "enum E{A}; if(true){let E=[1];}; E.A", "ambiguous member qualifier E")
}
