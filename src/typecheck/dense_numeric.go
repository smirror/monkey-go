package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func(c *checker)denseNumericBuiltin(call *builtinInvocation)*types.Type{
	receiver:=c.builtinArg(call,0,nil)
	if receiver.Kind()==types.Never{return receiver}
	element:=denseElement(receiver)
	if !types.RuntimeNumeric(element){
		c.errorAt(call.node.Span(),"%s requires Array, Matrix or Tensor with a concrete primitive numeric element type",call.name)
		return nil
	}
	switch call.name{
	case "dense_sum","dense_min","dense_max":return c.denseReductionType(call,receiver,element)
	default:return c.denseBinaryType(call,receiver,element)
	}
}
func denseElement(t *types.Type)*types.Type{
	switch t.Kind(){
	case types.Array,types.Matrix,types.Tensor:return t.Arguments()[0]
	default:return nil
	}
}
func(c *checker)denseReductionType(call *builtinInvocation,receiver,element *types.Type)*types.Type{
	if c.builtinArg(call,1,types.I64).Kind()==types.Never{return types.NeverType}
	result:=construct(types.Tensor,element)
	if rank,known:=receiver.SequenceRank();known {
		if rank==0{
			c.errorAt(call.node.Span(),"invalid reduction axis for rank zero")
			return nil
		}
		result,_=types.FixedTensor(element,rank-1)
	}
	if call.name=="dense_sum"{return result}
	return construct(types.Result,result,types.Text)
}
func denseLiteralHint(node ast.Expression,element *types.Type)*types.Type{
	switch node.(type){
	case *ast.ArrayLiteral:return construct(types.Array,element)
	case *ast.MatrixLiteral:return construct(types.Matrix,element)
	default:return nil
	}
}
func(c *checker)denseBinaryType(call *builtinInvocation,receiver,element *types.Type)*types.Type{
	right:=c.builtinArg(call,1,denseLiteralHint(call.node.Arguments[1],element))
	if right.Kind()==types.Never{return right}
	other:=denseElement(right)
	if other==nil{
		c.errorAt(call.node.Span(),"dense operands require numeric sequences")
		return nil
	}
	if !types.Equal(c.solver.Resolve(other),element){
		c.errorAt(call.node.Span(),"cannot assign %s to %s: dense elements must match",Display(other),Display(element))
		return nil
	}
	result:=c.denseBinaryResult(call,receiver,right,element)
	if result==nil{return nil}
	return construct(types.Result,result,types.Text)
}
func(c *checker)denseBinaryResult(call *builtinInvocation,left,right,element *types.Type)*types.Type{
	a,ak:=left.SequenceRank()
	b,bk:=right.SequenceRank()
	if call.name=="dense_matmul"{
		if invalidMatmulRank(left)||invalidMatmulRank(right){
			c.errorAt(call.node.Span(),"matmul requires compatible rank-two shapes")
			return nil
		}
	}
	if !ak||!bk{return construct(types.Tensor,element)}
	result,_:=types.FixedTensor(element,max(a,b))
	return result
}

func invalidMatmulRank(t *types.Type)bool {
	rank,known:=t.SequenceRank()
	return known && rank!=2
}
