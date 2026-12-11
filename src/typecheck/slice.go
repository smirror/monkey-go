package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Slicing returns a collection of the receiver's exact type, never Option.
// Context can supply the element type of a fresh array literal.
func (c *checker) sliceExpression(node *ast.SliceExpression, expected *types.Type, ret *returns) *types.Type {
	var hint *types.Type
	if _, ok := node.Left.(*ast.ArrayLiteral); ok && expected.Kind() == types.Array {
		hint = expected
	}
	receiver := c.expression(node.Left, hint, ret)
	if receiver == nil || receiver.Kind() == types.Never {
		return receiver
	}
	if receiver.Kind() != types.Array && receiver.Kind() != types.String {
		c.errorAt(node.Left.Span(), "cannot slice %s; expected Array or String", Display(receiver))
		return nil
	}
	for _, bound := range []ast.Expression{node.Start, node.Stop} {
		if bound == nil {
			continue
		}
		if value := c.expression(bound, types.I64, ret); value.Kind() == types.Never {
			return value
		}
	}
	return receiver
}
