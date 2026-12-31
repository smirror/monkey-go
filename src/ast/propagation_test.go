package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestHoleCopyAndVisitation(t *testing.T) {
	original := parseModifyProgram(t, "?body?")
	copied := ast.Modify(original, func(node ast.Node) ast.Node {
		if hole, ok := node.(*ast.HoleExpression); ok {
			hole.Name = "other"
		}
		return node
	})
	assertNodeString(t, original, "(?body?)")
	assertNodeString(t, copied, "(?other?)")
}

func TestPropagationCopyAndRendering(t *testing.T) {
	p := parseModifyProgram(t, "x?")
	n := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if n.String() != "(x?)" {
		t.Fatal(n.String())
	}
	if n.TokenLiteral() != "?" {
		t.Fatal("missing token")
	}
	copied := ast.Modify(p, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	m := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if m.Operand == n.Operand {
		t.Fatal("shared operand")
	}
}
