package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestTupleCopyTraversesElements(t *testing.T) {
	p := parseModifyProgram(t, "(1, (2,))")
	copied := ast.Modify(p, func(node ast.Node) ast.Node {
		if n, ok := node.(*ast.IntegerLiteral); ok {
			n.Value++
		}
		return node
	}).(*ast.Program)
	original := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral)
	changed := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral)
	if original.Elements[0].(*ast.IntegerLiteral).Value != 1 {
		t.Fatal("copy mutated original tuple")
	}
	if changed.Elements[0].(*ast.IntegerLiteral).Value != 2 {
		t.Fatal("tuple element not visited")
	}
	nested := changed.Elements[1].(*ast.TupleLiteral)
	if nested.Elements[0].(*ast.IntegerLiteral).Value != 3 {
		t.Fatal("nested tuple not visited")
	}
}

func TestTupleSyntaxRendering(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"(1,)", "(1,)"},
		{"(1, true)", "(1, true)"},
		{"((1,), ())", "((1,), ())"},
	} {
		node := parseModifyProgram(t, tc.source).Statements[0].(*ast.ExpressionStatement).Expression
		if node.TokenLiteral() != "(" {
			t.Fatal("incorrect tuple token")
		}
		if got := node.String(); got != tc.want {
			t.Fatalf("got %s, want %s", got, tc.want)
		}
	}
}
