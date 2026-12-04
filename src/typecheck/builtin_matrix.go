package typecheck

import "monkey-go/src/types"

func (c *checker) matrixGet(call *builtinInvocation, collection *types.Type) *types.Type {
	if collection.Kind() != types.Matrix {
		c.errorAt(call.node.Span(), "three-argument get requires Matrix")
		return nil
	}
	if len(call.args) != 3 {
		c.errorAt(call.node.Span(), "get(Matrix, row, column) requires exactly two coordinates")
		return nil
	}
	exits := false
	for i := 1; i < len(call.args); i++ {
		index := c.builtinArg(call, i, types.I64)
		exits = exits || index.Kind() == types.Never
	}
	if exits {
		return types.NeverType
	}
	return construct(types.Option, collection.Arguments()[0])
}

func (c *checker) matrixBuiltin(call *builtinInvocation) *types.Type {
	if call.name == "to_matrix" {
		return c.toMatrix(call)
	}
	matrix := c.builtinArg(call, 0, nil)
	if matrix.Kind() == types.Never {
		return matrix
	}
	element := typeArgument(matrix, types.Matrix, 0)
	if element == nil {
		c.errorAt(call.node.Span(), "%s requires Matrix", call.name)
		return nil
	}
	if call.name == "shape" {
		return construct(types.Tuple, types.I64, types.I64)
	}
	return construct(types.Array, construct(types.Array, element))
}

func (c *checker) toMatrix(call *builtinInvocation) *types.Type {
	wanted := typeArgument(typeArgument(call.expected, types.Result, 0), types.Matrix, 0)
	var hint *types.Type
	if wanted != nil {
		hint = construct(types.Array, construct(types.Array, wanted))
	}
	array := c.builtinArg(call, 0, hint)
	if array.Kind() == types.Never {
		return array
	}
	element := typeArgument(typeArgument(array, types.Array, 0), types.Array, 0)
	if element == nil {
		c.errorAt(call.node.Span(), "to_matrix requires Array[Array[T]]")
		return nil
	}
	return construct(types.Result, construct(types.Matrix, element), types.Text)
}
