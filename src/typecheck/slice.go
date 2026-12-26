package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Slicing returns a collection of the receiver's exact type, never Option.
// Context can supply the element type of a fresh array literal.
func (c *checker) sliceExpression(node *ast.SliceExpression, expected *types.Type, ret *returns) *types.Type {
	receiver := c.expression(node.Left, sliceReceiverHint(node.Left, expected), ret)
	if receiver == nil {
		return nil
	}
	if receiver.Kind() == types.Never {
		c.checkUnreachable([]ast.Expression{node.Start, node.Stop}, types.I64, ret)
		return receiver
	}
	switch receiver.Kind() {
	case types.Array, types.String:
		return c.sliceBounds(node, receiver, ret)
	default:
		c.needShape(receiver)
		c.errorAt(node.Left.Span(), "cannot slice %s; expected Array or String", Display(receiver))
		return nil
	}
}

func sliceReceiverHint(node ast.Expression, expected *types.Type) *types.Type {
	if _, ok := node.(*ast.ArrayLiteral); ok && expected.Kind() == types.Array {
		return expected
	}
	return nil
}

func (c *checker) sliceBounds(node *ast.SliceExpression, receiver *types.Type, ret *returns) *types.Type {
	bounds := []ast.Expression{node.Start, node.Stop}
	for i, bound := range bounds {
		if bound == nil {
			continue
		}
		if value := c.expression(bound, types.I64, ret); value.Kind() == types.Never {
			c.checkUnreachable(bounds[i+1:], types.I64, ret)
			return value
		}
	}
	return receiver
}
