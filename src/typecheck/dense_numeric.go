package typecheck

import "monkey-go/src/types"

func(c *checker)denseNumericBuiltin(call *builtinInvocation)*types.Type{
	receiver:=c.builtinArg(call,0,nil)
	if receiver.Kind()==types.Never{return receiver}
	element:=denseElement(receiver)
	if !types.RuntimeNumeric(element){
		c.errorAt(call.node.Span(),"%s requires Matrix or Tensor with a concrete primitive numeric element type",call.name)
		return nil
	}
	switch call.name{
	case "dense_sum","dense_min","dense_max":return c.denseReductionType(call,element)
	case "dense_matmul":return c.denseBinaryType(call,receiver)
	default:
		if receiver.Kind()!=types.Tensor{
			c.errorAt(call.node.Span(),"elementwise arithmetic requires Tensor; use toTensor() for Matrix")
			return nil
		}
		return c.denseBinaryType(call,receiver)
	}
}
func denseElement(t *types.Type)*types.Type{
	switch t.Kind(){
	case types.Matrix,types.Tensor:return t.Arguments()[0]
	default:return nil
	}
}
func(c *checker)denseReductionType(call *builtinInvocation,element *types.Type)*types.Type{
	if c.builtinArg(call,1,types.I64).Kind()==types.Never{return types.NeverType}
	result:=construct(types.Tensor,element)
	if call.name=="dense_sum"{return result}
	return construct(types.Result,result,types.Text)
}
func(c *checker)denseBinaryType(call *builtinInvocation,receiver *types.Type)*types.Type{
	if c.builtinArg(call,1,receiver).Kind()==types.Never{return types.NeverType}
	return construct(types.Result,receiver,types.Text)
}
