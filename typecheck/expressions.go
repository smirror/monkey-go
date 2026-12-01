package typecheck

import (
	"math/big"
	"monkey-go/ast"
	"monkey-go/types"
)

func (c *checker) expression(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	if node == nil {
		return types.UnitType
	}
	wanted := c.solver.Resolve(expected)
	typ := c.infer(node, wanted, ret)
	// Specialize a proven polymorphic value in a monomorphic callable or
	// inference-variable context; explicit quantified contexts keep it whole.
	if typ.Kind() == types.Quantified && (wanted.Kind() == types.Function || wanted.Kind() == types.Variable) {
		typ = types.Instantiate(typ)
	}
	if expected != nil {
		c.require(typ, expected, node.Span())
	}
	typ = c.solver.Resolve(typ)
	c.checkRigidScope(typ, node.Span())
	return c.note(node, typ)
}

func (c *checker) infer(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.IntegerLiteral:
		if types.Equal(expected, types.F64) {
			_, accuracy := new(big.Float).SetInt64(n.Value).Float64()
			if accuracy != big.Exact {
				c.errorAt(n.Span(), "integer literal is not exactly representable as f64")
				return nil
			}
			return types.F64
		}
		return types.I64
	case *ast.FloatLiteral:
		return types.F64
	case *ast.Boolean:
		return types.Bool
	case *ast.StringLiteral:
		return types.Text
	case *ast.UnitLiteral:
		return types.UnitType
	case *ast.Identifier:
		return c.read(n)
	case *ast.InfixExpression:
		return c.infix(n, ret)
	case *ast.PrefixExpression:
		return c.prefix(n, expected, ret)
	default:
		return c.composite(n, expected, ret)
	}
}

func (c *checker) composite(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.IfExpression:
		return c.conditional(n, expected, ret)
	case *ast.MatchExpression:
		return c.matchExpression(n, expected, ret)
	case *ast.ArrayLiteral:
		return c.array(n, expected, ret)
	case *ast.HashMapLiteral:
		return c.hashMap(n, expected, ret)
	case *ast.IndexExpression:
		collection := c.expression(n.Left, nil, ret)
		index := c.expression(n.Index, nil, ret)
		return c.indexType(collection, index, n.Span(), false)
	case *ast.CallExpression:
		return c.call(n, expected, ret)
	case *ast.FunctionLiteral:
		return c.function(n, expected)
	case *ast.MacroExpansion:
		return c.blockExpected(n.Body, expected, ret)
	default:
		c.errorAt(node.Span(), "unsupported expression %T", node)
		return nil
	}
}

func (c *checker) prefix(node *ast.PrefixExpression, expected *types.Type, ret *returns) *types.Type {
	var hint *types.Type
	switch node.Operator {
	case "!":
		hint = types.Bool
	case "-":
		if _, ok := node.Right.(*ast.IntegerLiteral); ok {
			hint = expected
		}
	}
	right := c.expression(node.Right, hint, ret)
	if right.Kind() == types.Never || right == nil {
		return right
	}
	if node.Operator == "!" {
		return types.Bool
	}
	operation, err := types.Unary(node.Operator, right)
	if err != nil {
		c.errorAt(node.Span(), "operator %s is not defined for %s", node.Operator, Display(right))
		return nil
	}
	return operation.Result
}

func (c *checker) conditional(node *ast.IfExpression, expected *types.Type, ret *returns) *types.Type {
	condition := c.expression(node.Condition, types.Bool, ret)
	truth := c.refineCondition(node.Condition, true, c.flow)
	falsity := c.refineCondition(node.Condition, false, c.flow)
	if node.Alternative == nil {
		left, after := c.inFlow(truth, func() *types.Type {
			return c.block(node.Consequence, ret)
		})
		c.afterBranches(node.Condition, left, after, types.UnitType, falsity)
		if condition.Kind() == types.Never || definitelyExits(node.Condition, left) {
			return types.NeverType
		}
		return types.UnitType
	}
	left, leftFlow := c.inFlow(truth, func() *types.Type {
		return c.blockExpected(node.Consequence, expected, ret)
	})
	right, rightFlow := c.inFlow(falsity, func() *types.Type {
		return c.blockExpected(node.Alternative, expected, ret)
	})
	c.afterBranches(node.Condition, left, leftFlow, right, rightFlow)
	if condition.Kind() == types.Never {
		return condition
	}
	if expected != nil {
		c.require(left, expected, node.Consequence.Span())
		c.require(right, expected, node.Alternative.Span())
	}
	return c.join(left, right)
}

func definitelyExits(condition ast.Expression, branch *types.Type) bool {
	literal, ok := condition.(*ast.Boolean)
	return ok && literal.Value && branch.Kind() == types.Never
}
