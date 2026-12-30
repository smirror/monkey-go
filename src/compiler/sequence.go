package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/methods"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *compiler) widenSequence(n ast.Expression) bool {
	if n == c.unpacked {
		return false
	}
	source, target := c.checked.SequenceCoercion(n)
	if target == nil {
		return false
	}
	c.unpackedExpression(n, types.Substitute(source, c.substitution))
	c.sequenceInstruction(n, "widen", target)
	return true
}

func (c *compiler) sequenceCall(n *ast.CallExpression, call semantic.Call) bool {
	if op, target := c.checked.TensorConstructor(n); target != nil {
		c.expression(n.Arguments[0])
		c.sequenceInstruction(n, op, target)
		return true
	}
	if call.Kind != semantic.IntrinsicCall || !methods.TypedSequence(call.Intrinsic) {
		return false
	}
	field := call.Field()
	switch c.nodeType(field.Left).Kind() {
	case types.Array, types.Tensor, types.Matrix:
	default:
		return false
	}
	sig := call.Signature
	if sig.Kind() != types.Function {
		return false
	}
	c.expression(field.Left)
	c.expression(n.Arguments[0])
	c.sequenceInstruction(n, call.Intrinsic, sig.Arguments()[0])
	return true
}

func (c *compiler) sequenceInstruction(n ast.Expression, op string, target *types.Type) {
	if target.Kind() == types.Never {
		return
	}
	index := c.typeTarget(types.Substitute(target, c.substitution))
	operand, ok := bytecode.SequenceOperand(op, index)
	if !ok {
		c.fail(n, "invalid sequence operation or descriptor limit exceeded")
		return
	}
	c.emit(bytecode.Sequence, operand, n.Span())
}
