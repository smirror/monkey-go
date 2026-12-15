package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Only pure bit expressions built from integer literals can acquire a
// contextual width. A computed value keeps its original descriptor.
func bitLiteral(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.PrefixExpression:
		if n.Operator == "~" {
			return bitLiteral(n.Right)
		}
	case *ast.InfixExpression:
		if !token.IsBitwise(n.Operator) {
			return false
		}
		return bitLiteral(n.Left) && bitLiteral(n.Right)
	}
	return literalfit.IntegerLiteral(expr)
}

func bitHint(expr ast.Expression, t *types.Type) *types.Type {
	if types.ScalarBase(t).Kind() == types.Integer && bitLiteral(expr) {
		return t
	}
	return nil
}

func (c *checker) bitwiseOperands(node *ast.InfixExpression, expected *types.Type, ret *returns) (*types.Type, *types.Type) {
	if bitLiteral(node.Left) && !bitLiteral(node.Right) {
		right := c.expression(node.Right, nil, ret)
		return c.expression(node.Left, bitHint(node.Left, right), ret), right
	}
	left := c.expression(node.Left, bitHint(node.Left, expected), ret)
	return left, c.expression(node.Right, bitHint(node.Right, left), ret)
}
