package typecheck

import "monkey-go/src/types"

// Rank and size are defined for every sequence rank, unlike dense views.
func (c *checker) sequenceMeasureBuiltin(call *builtinInvocation) *types.Type {
	receiver := c.builtinArg(call, 0, nil)
	switch receiver.Kind() {
	case types.Array, types.Matrix, types.Tensor:
		return types.I64
	case types.Never:
		return receiver
	default:
		c.errorAt(call.node.Span(), "unknown method %s on %s: requires Array, Matrix or Tensor", call.name[6:], Display(receiver))
		return nil
	}
}

func (c *checker) denseViewBuiltin(call *builtinInvocation) *types.Type {
	switch call.name {
	case "dense_rank", "dense_size":
		return c.sequenceMeasureBuiltin(call)
	default:
		return c.denseTransformBuiltin(call)
	}
}

func (c *checker) denseTransformBuiltin(call *builtinInvocation) *types.Type {
	receiver:=c.builtinArg(call,0,nil)
	switch receiver.Kind(){
	case types.Matrix,types.Tensor:
	case types.Never:return receiver
	default:
		c.errorAt(call.node.Span(),"%s requires Matrix or Tensor",call.name)
		return nil
	}
	switch call.name{
	case "slice_axis":
		for i:=1;i<len(call.args);i++{
			if c.builtinArg(call,i,types.I64).Kind()==types.Never{return types.NeverType}
		}
		return receiver
	default:
		return c.broadcastResult(call,receiver)
	}
}

func(c *checker)broadcastResult(call *builtinInvocation,receiver *types.Type)*types.Type{
	if receiver.Kind()!=types.Tensor{
		c.errorAt(call.node.Span(),"broadcastTo requires Tensor; use toTensor() for Matrix")
		return nil
	}
	if c.builtinArg(call,1,construct(types.Array,types.I64)).Kind()==types.Never{return types.NeverType}
	return construct(types.Result,construct(types.Tensor,receiver.Arguments()[0]),types.Text)
}
