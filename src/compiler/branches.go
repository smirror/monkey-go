package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) conditional(node *ast.IfExpression) {
	c.expression(node.Condition)
	otherwise := c.emit(bytecode.JumpFalse, 0, node.Condition.Span())
	c.block(node.Consequence)
	if node.Alternative == nil {
		c.emit(bytecode.Pop, 0, node.Consequence.Span())
		c.constant(bytecode.Literal{Kind: types.Unit}, node.Span())
	}
	end := c.emit(bytecode.Jump, 0, node.Span())
	c.patch(otherwise)
	if node.Alternative == nil {
		c.constant(bytecode.Literal{Kind: types.Unit}, node.Span())
	} else {
		c.block(node.Alternative)
	}
	c.patch(end)
}

func (c *compiler) logical(node *ast.InfixExpression) {
	c.expression(node.Left)
	skipOp := bytecode.JumpFalse
	skippedValue := false
	if node.Operator == "||" {
		skipOp = bytecode.JumpTrue
		skippedValue = true
	}
	skip := c.emit(skipOp, 0, node.Token.Span)
	c.expression(node.Right)
	end := c.emit(bytecode.Jump, 0, node.Span())
	c.patch(skip)
	c.constant(bytecode.Literal{Kind: types.Boolean, Bool: skippedValue}, node.Span())
	c.patch(end)
}
