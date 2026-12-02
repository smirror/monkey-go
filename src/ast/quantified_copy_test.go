package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestQuantifiedAnnotationCopiesBinders(t *testing.T) {
	original := parseModifyProgram(t, "let f: fn[T](T)->T = none()")
	copied := ast.Modify(original, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	before := original.Statements[0].(*ast.LetStatement).Name.Annotation
	after := copied.Statements[0].(*ast.LetStatement).Name.Annotation
	if before.TypeParameters[0] == after.TypeParameters[0] {
		t.Fatal("quantifier binder shared by copied AST")
	}
	if before.String() != after.String() {
		t.Fatal("quantified annotation changed during copy")
	}
}
