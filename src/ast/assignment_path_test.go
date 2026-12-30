package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestAssignmentPathOrder(t *testing.T) {
	program := parseModifyProgram(t, "a[1, 2] = 42")
	node := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	path := ast.AssignmentPathOf(node.Left)
	if path.Root.Value != "a" {
		t.Fatal("wrong root")
	}
	if len(path.Steps) != 1 {
		t.Fatal("missing subscript")
	}
	indices := path.Steps[0].(*ast.IndexExpression).Indices()
	if len(indices) != 2 {
		t.Fatal("missing index")
	}
	if indices[0].String() != "1" {
		t.Fatal("outer index first")
	}
	if indices[1].String() != "2" {
		t.Fatal("inner index last")
	}
}

func TestAssignmentPathInvalidRootAndMacro(t *testing.T) {
	for _, expr := range []ast.Expression{
		nil, &ast.IndexExpression{}, &ast.MacroExpansion{},
		&ast.MacroExpansion{Body: &ast.BlockStatement{Statements: []ast.Statement{&ast.ReturnStatement{}}}},
		&ast.IndexExpression{Left: &ast.ArrayLiteral{}, Index: &ast.IntegerLiteral{}},
	} {
		if path := ast.AssignmentPathOf(expr); path.Root != nil {
			t.Fatal("invalid path accepted")
		}
	}
	name := &ast.Identifier{Value: "a"}
	expansion := &ast.MacroExpansion{Body: &ast.BlockStatement{Statements: []ast.Statement{
		&ast.ExpressionStatement{Expression: &ast.IndexExpression{Left: name, Index: &ast.IntegerLiteral{Value: 1}}},
	}}}
	path := ast.AssignmentPathOf(expansion)
	if path.Root != name {
		t.Fatal("macro root lost")
	}
	if len(path.Steps) != 1 {
		t.Fatal("macro path lost")
	}
}

func TestMixedAssignmentPathOrder(t *testing.T) {
	program := parseModifyProgram(t, "a[1, 2].p.xs[3].x = 42")
	node := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	path := ast.AssignmentPathOf(node.Left)
	if path.Root.Value != "a" || len(path.Steps) != 5 {
		t.Fatal("wrong assignment path")
	}
	if len(path.Steps[0].(*ast.IndexExpression).Indices()) != 2 ||
		path.Steps[1].(*ast.FieldExpression).Name.Literal != "p" ||
		path.Steps[2].(*ast.FieldExpression).Name.Literal != "xs" ||
		path.Steps[3].(*ast.IndexExpression).Indices()[0].String() != "3" ||
		path.Steps[4].(*ast.FieldExpression).Name.Literal != "x" {
		t.Fatal("incorrect path step order")
	}
}
