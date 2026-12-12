package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalDynamicExpression(node *ast.DynamicExpression,env *object.Environment)object.Object{
	value:=eval(node.Value,env)
	if isEvaluationExit(value){return value}
	packed,ok:=object.NewDynamicValue(node.Target.DynamicContract(),value)
	if !ok{return newError("invalid checked dynamic interface value")}
	return packed
}

func evalDynamicMethod(node *ast.CallExpression,field *ast.FieldExpression,packed *object.DynamicValue,env *object.Environment)object.Object{
	if _,ok:=packed.Contract().Method(field.Name.Literal);!ok{return newError("method not in dynamic interface contract")}
	fn,ok:=env.LookupNominalMethod(packed.Value(),field.Name.Literal)
	if !ok{return newError("checked dynamic method is not available")}
	signature:=types.BindReceiverOnly(fn.Signature,packed.Layout())
	if signature.Kind()!=types.Function{return newError("invalid checked dynamic method signature")}
	call:=*node
	call.CheckedSignature=signature
	return applyUserMethod(&call,packed.Value(),fn,env)
}
