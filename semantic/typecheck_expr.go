package semantic

import (
	"math/big"
	"monkey-go/ast"
	"monkey-go/token"
	"monkey-go/types"
)

func (c *checker) expression(node ast.Expression, expected *types.Type, scope *returnTypes) *types.Type {
	if node == nil {
		return types.UnitType
	}
	result := c.expressionType(node, expected, scope)
	c.result.Types[node] = result
	return result
}

func (c *checker) expressionType(node ast.Expression, expected *types.Type, scope *returnTypes) *types.Type {
	switch node := node.(type) {
	case *ast.IntegerLiteral:
		return c.integerLiteral(node, expected)
	case *ast.FloatLiteral:
		return types.F64
	case *ast.Boolean:
		return types.Bool
	case *ast.StringLiteral:
		return types.Text
	case *ast.UnitLiteral:
		return types.UnitType
	case *ast.Identifier:
		return c.identifierExpected(node, expected)
	case *ast.PrefixExpression:
		return c.prefix(node, expected, scope)
	case *ast.InfixExpression:
		return c.infix(node, scope)
	case *ast.IfExpression:
		return c.conditional(node, expected, scope)
	case *ast.MacroExpansion:
		return c.block(node.Body, expected, scope)
	default:
		return c.composite(node, expected, scope)
	}
}

func (c *checker) composite(node ast.Expression, expected *types.Type, scope *returnTypes) *types.Type {
	switch node := node.(type) {
	case *ast.ArrayLiteral:
		return c.array(node, expected, scope)
	case *ast.HashMapLiteral:
		return c.hashMap(node, expected, scope)
	case *ast.IndexExpression:
		return c.index(node, scope)
	case *ast.FunctionLiteral:
		return c.function(node, expected, 0)
	case *ast.CallExpression:
		return c.call(node, expected, scope)
	default:
		return c.error(node, "unsupported typed expression %T", node)
	}
}

func (c *checker) integerLiteral(node *ast.IntegerLiteral, expected *types.Type) *types.Type {
	if types.Equal(expected, types.F64) {
		// Contextual literal fitting is not a general implicit conversion.
		// A future typed backend must lower this integer token as an f64.
		if _, accuracy := new(big.Float).SetInt64(node.Value).Float64(); accuracy != big.Exact {
			return c.error(node, "integer literal is not exactly representable as f64")
		}
		return types.F64
	}
	return types.I64
}

func (c *checker) identifier(node *ast.Identifier) *types.Type {
	id := c.result.References[node].Binding
	if typ := c.result.BindingTypes[id]; typ != nil {
		return typ
	}
	if _, ok := c.result.BindingSchemes[id]; ok {
		return c.error(node, "polymorphic function %s requires a call or a concrete callable context", node.Value)
	}
	if c.result.Bindings[id].Kind == BuiltinBinding {
		return c.error(node, "builtin %s requires a direct call in this checker", node.Value)
	}
	return c.error(node, "type of %s is unavailable; add an annotation or use a typed binding", node.Value)
}

func (c *checker) prefix(node *ast.PrefixExpression, expected *types.Type, scope *returnTypes) *types.Type {
	var operandExpected *types.Type
	switch node.Operator {
	case token.BANG:
		operandExpected = types.Bool
	case token.MINUS:
		operandExpected = expected
	}
	right := c.expression(node.Right, operandExpected, scope)
	if right == nil || right.Kind() == types.Never {
		return right
	}
	if node.Operator == token.BANG && !c.require(node.Right, right, types.Bool) {
		return nil
	}
	op, err := types.Unary(node.Operator, right)
	if err != nil {
		return c.error(node, "operator %s is not defined for %s", node.Operator, types.SourceString(right))
	}
	c.result.Operations[node] = op
	return op.Result
}

func (c *checker) infix(node *ast.InfixExpression, scope *returnTypes) *types.Type {
	switch node.Operator {
	case token.ASSIGN, token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.ASTERISK_ASSIGN, token.SLASH_ASSIGN:
		return c.assignment(node, scope)
	case token.AND, token.OR:
		return c.logical(node, scope)
	}
	left := c.expression(node.Left, nil, scope)
	right := c.expression(node.Right, nil, scope)
	return c.binary(node, node.Operator, left, right)
}

func (c *checker) binary(node ast.Node, operator string, left, right *types.Type) *types.Type {
	if left == nil || right == nil {
		return nil
	}
	if left.Kind() == types.Never || right.Kind() == types.Never {
		return types.NeverType
	}
	if !types.Concrete(left) || !types.Concrete(right) {
		return c.error(node, "operator %s requires a type annotation or concrete operands", operator)
	}
	op, err := types.Binary(operator, left, right)
	if err != nil {
		return c.error(node, "operator %s is not defined for %s and %s", operator, types.SourceString(left), types.SourceString(right))
	}
	c.result.Operations[node] = op
	return op.Result
}

func (c *checker) logical(node *ast.InfixExpression, scope *returnTypes) *types.Type {
	left := c.expression(node.Left, types.Bool, scope)
	right := c.expression(node.Right, types.Bool, scope)
	leftOK := c.require(node.Left, left, types.Bool)
	rightOK := c.require(node.Right, right, types.Bool)
	if !leftOK || !rightOK {
		return nil
	}
	if left.Kind() == types.Never {
		return left
	}
	if right.Kind() == types.Never {
		if literal, ok := node.Left.(*ast.Boolean); ok && literal.Value == (node.Operator == token.AND) {
			return right
		}
	}
	c.result.Operations[node] = types.Operation{Result: types.Bool, Evaluation: types.ShortCircuit}
	return types.Bool
}

func (c *checker) assignment(node *ast.InfixExpression, scope *returnTypes) *types.Type {
	name, ok := assignmentName(node.Left)
	if !ok {
		return c.error(node.Left, "assignment requires a binding")
	}
	target := c.identifier(name)
	c.result.Types[name] = target
	c.result.Types[node.Left] = target
	var expected *types.Type
	if node.Operator == token.ASSIGN {
		expected = target
	}
	value := c.expression(node.Right, expected, scope)
	if node.Operator != token.ASSIGN {
		value = c.binary(node, node.Operator[:1], target, value)
	}
	if !c.require(node, value, target) {
		return nil
	}
	return value
}

func (c *checker) conditional(node *ast.IfExpression, expected *types.Type, scope *returnTypes) *types.Type {
	condition := c.expression(node.Condition, types.Bool, scope)
	c.require(node.Condition, condition, types.Bool)
	if node.Alternative == nil {
		body := c.block(node.Consequence, nil, scope)
		if condition.Kind() == types.Never {
			return condition
		}
		if literal, ok := node.Condition.(*ast.Boolean); ok && literal.Value && body.Kind() == types.Never {
			return body
		}
		return types.UnitType
	}
	left := c.block(node.Consequence, expected, scope)
	right := c.block(node.Alternative, expected, scope)
	if condition.Kind() == types.Never {
		return condition
	}
	return joinTypes(left, right)
}
