package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) conditional(node *ast.IfExpression, expected *types.Type, ret *returns) *types.Type {
	condition := c.expression(node.Condition, types.Bool, ret)
	truth := c.refineCondition(node.Condition, true, c.flow)
	falsity := c.refineCondition(node.Condition, false, c.flow)
	if node.Alternative == nil {
		left, after := c.inFlow(truth, func() *types.Type {
			return c.block(node.Consequence, ret)
		})
		c.afterBranches(node.Condition, flowBranch{left, after}, flowBranch{types.UnitType, falsity})
		if condition.Kind() == types.Never || definitelyExits(node.Condition, left) {
			return types.NeverType
		}
		return types.UnitType
	}
	before := len(c.result.Diagnostics)
	left, leftFlow := c.inFlow(truth, func() *types.Type {
		return c.blockExpected(node.Consequence, expected, ret)
	})
	right, rightFlow := c.inFlow(falsity, func() *types.Type {
		return c.blockExpected(node.Alternative, expected, ret)
	})
	c.afterBranches(node.Condition, flowBranch{left, leftFlow}, flowBranch{right, rightFlow})
	if condition.Kind() == types.Never {
		return condition
	}
	if expected != nil && len(c.result.Diagnostics) == before {
		c.require(left, expected, node.Consequence.Span())
		c.require(right, expected, node.Alternative.Span())
	}
	return c.join(left, right)
}

func definitelyExits(condition ast.Expression, branch *types.Type) bool {
	literal, ok := condition.(*ast.Boolean)
	return ok && literal.Value && branch.Kind() == types.Never
}
