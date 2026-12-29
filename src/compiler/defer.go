package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
)

// Reuse ordinary call lowering, including specialization, receiver resolution
// and lazy arguments. Only the outer call's invocation is delayed. An argument
// can itself contain a block with another defer, so save the enclosing target.
func (c *compiler) expressionStatement(n *ast.ExpressionStatement) {
	if !n.Deferred {
		c.expression(n.Expression)
		return
	}
	call, ok := n.Expression.(*ast.CallExpression)
	if !ok {
		c.fail(n, "defer requires a call")
		return
	}
	if c.frame == 0 || c.deferDepth == 0 {
		c.fail(n, "defer requires a call in a function block")
		return
	}
	outer := c.deferredCall
	c.deferredCall = call
	c.expression(call)
	if c.deferredCall != nil {
		c.fail(n, "unsupported compiled deferred invocation")
	}
	c.deferredCall = outer
}

func (c *compiler) emitInvocation(n *ast.CallExpression, op bytecode.Opcode, arg uint32) int {
	if n == c.deferredCall {
		c.emit(bytecode.OpDefer, 0, n.Span())
		c.deferredCall = nil
	}
	return c.emit(op, arg, n.Span())
}
