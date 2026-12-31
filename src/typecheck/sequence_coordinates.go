package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) sequenceGetType(call *builtinInvocation, receiver *types.Type) *types.Type {
	rank, known := receiver.SequenceRank()
	count := len(call.args) - 1
	if count == 1 {
		return c.singleCoordinateType(call, receiver, rank, known)
	}
	if known && count != rank {
		c.coordinateArityError(call, rank, count)
		return nil
	}
	for i := 1; i < len(call.args); i++ {
		if c.builtinArg(call, i, types.I64).Kind() == types.Never {
			return types.NeverType
		}
	}
	return construct(types.Option, receiver.Arguments()[0])
}

func (c *checker) singleCoordinateType(call *builtinInvocation, receiver *types.Type, rank int, known bool) *types.Type {
	syntax := call.node.Arguments[1]
	arg := c.builtinArg(call, 1, c.coordinateHint(call, syntax, rank, known))
	if arg.Kind() == types.Never {
		return arg
	}
	c.checkCoordinateType(call, arg, rank, known)
	return construct(types.Option, receiver.Arguments()[0])
}

func (c *checker) coordinateHint(call *builtinInvocation, syntax ast.Expression, rank int, known bool) *types.Type {
	switch literal := syntax.(type) {
	case *ast.IntegerLiteral:
		return types.I64
	case *ast.ArrayLiteral:
		if known && len(literal.Elements) != rank {
			c.coordinateArityError(call, rank, len(literal.Elements))
		}
		return construct(types.Array, types.I64)
	default:
		return nil
	}
}

func (c *checker) checkCoordinateType(call *builtinInvocation, arg *types.Type, rank int, known bool) {
	span := call.node.Arguments[1].Span()
	if arg.Kind() == types.Array {
		c.require(arg, construct(types.Array, types.I64), span)
		return
	}
	if known && rank != 1 {
		c.coordinateArityError(call, rank, 1)
	}
	c.require(arg, types.I64, span)
}

func (c *checker) coordinateArityError(call *builtinInvocation, rank, count int) {
	if rank == 2 {
		c.errorAt(call.node.Span(), "get(Matrix, row, column) requires exactly two coordinates, got %d", count)
		return
	}
	c.errorAt(call.node.Span(), "get requires exactly %d coordinates, got %d", rank, count)
}

func (c *checker) sequenceTransposeType(call *builtinInvocation, receiver *types.Type) *types.Type {
	switch receiver.Kind() {
	case types.Array, types.Matrix, types.Tensor:
	default:
		c.errorAt(call.node.Span(), "transpose requires Array, Matrix or Tensor")
		return nil
	}
	if len(call.args) == 1 {
		if receiver.Kind() == types.Matrix {
			return receiver
		}
		c.arity(call.node, 2, 2)
		return nil
	}
	if c.builtinArg(call, 1, construct(types.Array, types.I64)).Kind() == types.Never {
		return types.NeverType
	}
	return receiver
}
