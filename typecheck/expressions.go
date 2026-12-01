package typecheck

import (
	"monkey-go/ast"
	"monkey-go/token"
	"monkey-go/types"
)

func (c *checker) expression(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	if node == nil {
		return types.UnitType
	}
	typ := c.infer(node, c.solver.Resolve(expected), ret)
	if expected != nil {
		c.require(typ, expected, node.Span())
	}
	return c.note(node, c.solver.Resolve(typ))
}

func (c *checker) infer(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.IntegerLiteral:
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
		return c.prefix(n, ret)
	default:
		return c.composite(n, expected, ret)
	}
}

func (c *checker) composite(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.IfExpression:
		return c.conditional(n, expected, ret)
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

func (c *checker) prefix(node *ast.PrefixExpression, ret *returns) *types.Type {
	right := c.expression(node.Right, nil, ret)
	if right.Kind() == types.Never || right == nil {
		return right
	}
	if node.Operator == "!" {
		return types.Bool // Preserve existing truthiness, even for generic values.
	}
	operation, err := types.Unary(node.Operator, right)
	if err != nil {
		c.errorAt(node.Span(), "operator %s is not defined for %s", node.Operator, Display(right))
		return nil
	}
	return operation.Result
}

func (c *checker) conditional(node *ast.IfExpression, expected *types.Type, ret *returns) *types.Type {
	condition := c.expression(node.Condition, nil, ret)
	if node.Alternative == nil {
		left := c.block(node.Consequence, ret)
		if condition.Kind() == types.Never || definitelyExits(node.Condition, left) {
			return types.NeverType
		}
		return types.UnitType
	}
	left := c.blockExpected(node.Consequence, expected, ret)
	right := c.blockExpected(node.Alternative, expected, ret)
	if condition.Kind() == types.Never {
		return condition
	}
	if expected != nil {
		c.require(left, expected, node.Consequence.Span())
		c.require(right, expected, node.Alternative.Span())
	}
	return c.join(left, right)
}

func (c *checker) infix(node *ast.InfixExpression, ret *returns) *types.Type {
	switch node.Operator {
	case token.ASSIGN, token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.ASTERISK_ASSIGN, token.SLASH_ASSIGN:
		return c.assignment(node, ret)
	default:
		left := c.expression(node.Left, nil, ret)
		right := c.expression(node.Right, nil, ret)
		return c.binary(node, node.Operator, left, right)
	}
}

func (c *checker) binary(node *ast.InfixExpression, operator string, left, right *types.Type) *types.Type {
	if left == nil || right == nil {
		return nil
	}
	if left.Kind() == types.Never {
		return left
	}
	switch operator {
	case "&&", "||":
		c.result.Operations[node] = types.Operation{Result: types.Bool, Evaluation: types.ShortCircuit}
		return types.Bool
	}
	if right.Kind() == types.Never {
		return right
	}
	switch operator {
	case "==", "!=":
		// Runtime equality covers all ordinary values, including unions.
		if !types.Concrete(left) || !types.Concrete(right) {
			c.result.Operations[node] = types.Operation{Result: types.Bool}
			return types.Bool
		}
	}
	op, err := types.Binary(operator, left, right)
	if err != nil {
		c.errorAt(node.Span(), "operator %s is not defined for %s and %s; annotate ambiguous operands", operator, Display(left), Display(right))
		return nil
	}
	c.result.Operations[node] = op
	return op.Result
}

func assignmentIdentifier(node ast.Expression) *ast.Identifier {
	switch value := node.(type) {
	case *ast.Identifier:
		return value
	case *ast.MacroExpansion:
		if len(value.Body.Statements) == 1 {
			if stmt, ok := value.Body.Statements[0].(*ast.ExpressionStatement); ok {
				return assignmentIdentifier(stmt.Expression)
			}
		}
	}
	return nil
}

func (c *checker) assignment(node *ast.InfixExpression, ret *returns) *types.Type {
	name := assignmentIdentifier(node.Left)
	if name == nil {
		return nil // Name resolver reports invalid targets.
	}
	target := c.read(name)
	c.note(name, target)
	if node.Operator == token.ASSIGN {
		right := c.expression(node.Right, target, ret)
		if right.Kind() == types.Never {
			return right
		}
		return target
	}
	right := c.expression(node.Right, nil, ret)
	value := c.binary(node, node.Operator[:1], target, right)
	c.require(value, target, node.Span())
	if value.Kind() == types.Never {
		return value
	}
	return target
}

func definitelyExits(condition ast.Expression, branch *types.Type) bool {
	literal, ok := condition.(*ast.Boolean)
	return ok && literal.Value && branch.Kind() == types.Never
}
