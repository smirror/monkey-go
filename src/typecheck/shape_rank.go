package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) shapeResultType(element *types.Type, shape ast.Expression) *types.Type {
	literal, ok := shape.(*ast.ArrayLiteral)
	if !ok {
		return construct(types.Tensor, element)
	}
	rank := len(literal.Elements)
	if rank > types.MaxSourceTensorRank {
		c.errorAt(shape.Span(), "Tensor rank exceeds maximum %d", types.MaxSourceTensorRank)
		return nil
	}
	result, _ := types.FixedTensor(element, rank)
	return result
}
func (c *checker) shapeTransformResult(call *builtinInvocation, receiver *types.Type) *types.Type {
	switch receiver.Kind() {
	case types.Array, types.Matrix, types.Tensor:
	default:
		c.errorAt(call.node.Span(), "%s requires Array, Matrix or Tensor", call.name)
		return nil
	}
	if c.builtinArg(call, 1, construct(types.Array, types.I64)).Kind() == types.Never {
		return types.NeverType
	}
	result := c.shapeResultType(receiver.Arguments()[0], call.node.Arguments[1])
	if result == nil {
		return nil
	}
	return construct(types.Result, result, types.Text)
}
