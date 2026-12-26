package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) sliceExpression(node *ast.SliceExpression, expected *types.Type, ret *returns) *types.Type {
	receiver := c.expression(node.Left, sliceReceiverHint(node.Left, expected), ret)
	if receiver == nil {
		return nil
	}
	missing := receiver.Kind() == types.None && node.Indexed()
	if receiver.Kind() == types.Never || missing {
		c.checkUnreachable(node.Bounds(), types.I64, ret)
		return receiver
	}
	if !node.Indexed() || receiver.Kind() != types.Union {
		return c.slicePresent(node, receiver, ret)
	}
	// Direct lookup yields T | None. Do not unwrap a stored Option<T>.
	payload := noneAlternative(receiver, false)
	before := c.flow
	value, after := c.inFlow(before, func() *types.Type {
		return c.slicePresent(node, payload, ret)
	})
	c.flow = mergeNormalFlow(flowBranch{value, after}, flowBranch{types.NoneType, before})
	if value == nil {
		return nil
	}
	return c.join(value, types.NoneType)
}

func sliceReceiverHint(node ast.Expression, expected *types.Type) *types.Type {
	if _, ok := node.(*ast.ArrayLiteral); ok && expected.Kind() == types.Array {
		return expected
	}
	if _, ok := node.(*ast.MatrixLiteral); ok && expected.Kind() == types.Matrix {
		return expected
	}
	return nil
}

func (c *checker) slicePresent(node *ast.SliceExpression, receiver *types.Type, ret *returns) *types.Type {
	if node.Columns != nil && receiver.Kind() != types.Matrix {
		c.errorAt(node.Left.Span(), "two-axis slice requires Matrix, got %s", Display(receiver))
		return nil
	}
	linear := receiver.Kind() == types.Array || receiver.Kind() == types.String
	if node.Columns == nil && !linear {
		c.needShape(receiver)
		c.errorAt(node.Left.Span(), "cannot slice %s; expected Array or String", Display(receiver))
		return nil
	}
	return c.sliceBounds(node.Bounds(), receiver, ret)
}

func (c *checker) sliceBounds(bounds []ast.Expression, receiver *types.Type, ret *returns) *types.Type {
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
