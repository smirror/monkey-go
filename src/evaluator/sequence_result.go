package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// Restore the canonical physical value matching a checked sequence result.
// Keep Err and evaluator errors intact; unchecked calls retain compatibility.
func normalizeSequenceCallResult(node *ast.CallExpression,value object.Object)object.Object{
	if node.CheckedSignature.Kind()!=types.Function||isEvaluationExit(value){return value}
	target:=node.CheckedSignature.Arguments()[0]
	if target.Kind()==types.Result{
		r,ok:=value.(*object.Result)
		if !ok{return value}
		payload,success:=r.Get()
		if !success{return value}
		out:=normalizeSequenceValue(payload,target.Arguments()[0])
		if isEvaluationExit(out){return out}
		return builtin.Ok(out)
	}
	return normalizeSequenceValue(value,target)
}

func normalizeSequenceValue(value object.Object,target *types.Type)object.Object{
	switch target.Kind(){
	case types.Array,types.Matrix,types.Tensor:
	default:return value
	}
	dense,ok:=denseValue(value)
	if !ok{return newError("invalid checked sequence result")}
	if _,known:=target.SequenceRank();!known{return dense.tensor}
	out,ok:=fixedTensorValue(dense.tensor,target)
	if !ok{return newError("invalid checked sequence result rank")}
	return out
}
