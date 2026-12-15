package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"monkey-go/src/builtin"
)

// Keep ordinary scalar arithmetic and its overflow/finite-float diagnostics.
// Shape errors are recoverable; arithmetic diagnostics are never converted
// to Err or ignored by an empty/failed operation.
type denseOperand struct{
	tensor *object.Tensor
	fixed bool
}

func denseValue(v object.Object)(denseOperand,bool){
	switch x:=v.(type){
	case *object.Array:
		t,ok:=x.ToTensor()
		return denseOperand{tensor:t,fixed:true},ok
	case *object.Tensor:return denseOperand{tensor:x},true
	case *object.Matrix:return denseOperand{tensor:x.ToTensor(),fixed:true},true
	default:return denseOperand{},false
	}
}
func evalDenseNumericMember(node *ast.CallExpression,op string,receiver object.Object,env *object.Environment)object.Object{
	args:=evalArguments(node.Arguments,nil,env)
	if len(args)==1&&isEvaluationExit(args[0]){return args[0]}
	if len(args)!=1{return newError("%s requires exactly one argument",op)}
	left,ok:=denseValue(receiver)
	if !ok{return newError("%s requires Matrix or Tensor",op)}
	element:=denseCheckedElement(node)
	var result object.Object
	switch op{
	case "dense_sum","dense_min","dense_max":
		result=evalDenseReduction(op,left.tensor,args[0],element)
	default:
		result=evalDenseBinary(op,left,args[0],element)
	}
	return normalizeSequenceCallResult(node,result)
}
func denseCheckedElement(node *ast.CallExpression)*types.Type{
	if node.CheckedSignature.Kind()!=types.Function{return nil}
	params:=node.CheckedSignature.Parameters()
	if len(params)==0{return nil}
	return denseDescriptor(params[0].Type)
}
func denseDescriptor(t *types.Type)*types.Type{
	switch t.Kind(){
	case types.Array,types.Tensor,types.Matrix:return t.Arguments()[0]
	default:return nil
	}
}
// Compatibility interpreter has no descriptor for empty containers. Infer
// from the first logical element of either operand, default i64 if both empty.
func denseNumericElement(checked *types.Type,operands ...*object.Tensor)*types.Type{
	if checked!=nil{return checked}
	for _,operand:=range operands{
		if first,ok:=operand.FlatAt(0);ok{return object.NumberDescriptor(first)}
	}
	return types.I64
}
func validDenseNumber(v object.Object,element *types.Type)bool{
	return types.Equal(object.NumberDescriptor(v),element)&&object.FiniteNumber(v)
}
func denseResult(t *object.Tensor,fixed bool)object.Object{
	if !fixed{return builtin.Ok(t)}
	switch len(t.Shape()) {
	case 1:
		a,ok:=t.AsArray()
		if !ok{return newError("invalid rank-one result")}
		return builtin.Ok(a)
	case 2:
		m,ok:=t.AsMatrix()
		if !ok{return newError("invalid rank-two result")}
		return builtin.Ok(m)
	}
	return builtin.Ok(t)
}
func denseFailure(message string)object.Object{
	return builtin.Err(&object.String{Value:message})
}
func denseOutput(shape []int,values []object.Object)object.Object{
	out,ok:=object.NewTensor(shape,values)
	if !ok{return newError("invalid dense numeric output")}
	return out
}
