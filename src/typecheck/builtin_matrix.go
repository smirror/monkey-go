package typecheck

import "monkey-go/src/types"

func (c *checker) sequenceShapeBuiltin(call *builtinInvocation) *types.Type {
	receiver := c.builtinArg(call, 0, nil)
	switch receiver.Kind() {
	case types.Array, types.Matrix, types.Tensor:
		return construct(types.Array, types.I64)
	case types.Never:
		return receiver
	default:
		c.errorAt(call.node.Span(), "unknown method shape on %s: requires Array, Matrix or Tensor", Display(receiver))
		return nil
	}
}

func (c *checker) matrixBuiltin(call *builtinInvocation) *types.Type {
	if call.name == "to_matrix" {
		return c.toMatrix(call)
	}
	matrix := c.builtinArg(call, 0, nil)
	if matrix.Kind() == types.Never {
		return matrix
	}
	if call.name == "transpose" {
		return c.sequenceTransposeType(call, matrix)
	}
	if call.name=="reshape"{return c.shapeTransformResult(call,matrix)}
	if call.name=="flatten"{return c.flattenType(call,matrix)}
	if matrix.Kind()==types.Tensor {return c.tensorBuiltin(call,matrix)}
	return c.matrixOperation(call,matrix)
}

func(c *checker)matrixOperation(call *builtinInvocation,matrix *types.Type)*types.Type{
	element := typeArgument(matrix, types.Matrix, 0)
	if element == nil {
		c.errorAt(call.node.Span(), "%s requires Matrix", call.name)
		return nil
	}
	switch call.name {
	case "to_tensor":return construct(types.Tensor,element)
	case "to_array":return construct(types.Array,construct(types.Array,element))
	default:c.errorAt(call.node.Span(),"%s requires Tensor",call.name);return nil
	}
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

func(c *checker) tensorBuiltin(call *builtinInvocation,t *types.Type)*types.Type{
	c.errorAt(call.node.Span(),"%s is not a Tensor method",call.name)
	return nil
}

func(c *checker) flattenType(call *builtinInvocation,receiver *types.Type)*types.Type {
	switch receiver.Kind(){
	case types.Array,types.Matrix,types.Tensor:
		return construct(types.Array,receiver.Arguments()[0])
	default:
		c.errorAt(call.node.Span(),"flatten requires Array, Matrix or Tensor")
		return nil
	}
}
