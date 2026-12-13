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
	case "transpose":
		if !c.arity(call.node,1,1){return nil}
		return matrix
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
	switch call.name{
	case "transpose":
		if !c.arity(call.node,2,2){return nil}
		if c.builtinArg(call,1,construct(types.Array,types.I64)).Kind()==types.Never{return types.NeverType}
		return t
	case "reshape":
		arg:=c.builtinArg(call,1,construct(types.Array,types.I64))
		if arg.Kind()==types.Never{return arg}
		return construct(types.Result,t,types.Text)
	default:c.errorAt(call.node.Span(),"%s is not a Tensor method",call.name);return nil
	}
}

func(c *checker) tensorGet(call *builtinInvocation,t *types.Type)*types.Type{
	if len(call.args)!=2{c.errorAt(call.node.Span(),"get(Tensor, indices) requires an array of coordinates");return nil}
	arg:=c.builtinArg(call,1,construct(types.Array,types.I64))
	if arg.Kind()==types.Never{return arg}
	return construct(types.Option,t.Arguments()[0])
}
