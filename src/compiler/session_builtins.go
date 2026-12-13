package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
)

// Direct calls only: capability-dependent values are not part of the
// context-independent BuiltinValue allowlist.
func (c *compiler) sessionBuiltinCall(n *ast.CallExpression, name string) {
	if len(n.Arguments) > bytecode.MaxStack {
		c.fail(n, "compiled builtin arity exceeds stack limit")
		return
	}
	if name == "args" {
		if len(n.Arguments) != 0 {
			c.fail(n, "invalid args arity")
			return
		}
		c.emit(bytecode.Arguments, 0, n.Span())
		return
	}
	for _, arg := range n.Arguments {
		c.expression(arg)
	}
	c.emit(bytecode.Print, uint32(len(n.Arguments)), n.Span())
}
