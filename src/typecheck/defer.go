package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

// The cleanup must produce Unit, independently of the enclosing tail's
// context. Only evaluation of the callee and eager operands can prevent
// registration from falling through, not a non-returning cleanup itself.
func (c *checker) deferredCall(call *ast.CallExpression, ret *returns) *types.Type {
	c.expression(call, types.UnitType, ret)
	if c.nodes[call.Function].Kind() == types.Never {
		return types.NeverType
	}
	modes := c.result.CallModes[call]
	for i, arg := range call.Arguments {
		if i < len(modes) && modes[i] != semantic.Eager {
			continue
		}
		if c.nodes[arg].Kind() == types.Never {
			return types.NeverType
		}
	}
	return types.UnitType
}

// A Unit tail must not hide a discarded Result in an earlier statement,
// a loop iteration or a branch with no else. Bindings and assignments
// retain the value; nested functions check their own bodies independently.
func (c *checker) discardTailInDefer(body *ast.BlockStatement, ret *returns) {
	if !ret.deferBody || body == nil {
		return
	}
	if len(body.Statements) != 0 {
		c.discardInDefer(body.Statements[len(body.Statements)-1])
	}
}

func (c *checker) discardInDefer(stmt ast.Statement) {
	expr, ok := stmt.(*ast.ExpressionStatement)
	if !ok || expr.Deferred {
		return
	}
	if op, ok := expr.Expression.(*ast.InfixExpression); ok && token.IsAssignment(op.Operator) {
		return
	}
	c.deferDiscards = append(c.deferDiscards, expr)
}

// Wait until recursive return types have settled.
func (c *checker) checkDeferDiscards() {
	for _, stmt := range c.deferDiscards {
		if includesResult(c.nodes[stmt]) {
			c.errorAt(stmt.Span(), "cannot implicitly discard Result in a defer block")
		}
	}
}

func includesResult(t *types.Type) bool {
	if t.Kind() == types.Result {
		return true
	}
	return t.Kind() == types.Union && slices.ContainsFunc(t.Arguments(), includesResult)
}
