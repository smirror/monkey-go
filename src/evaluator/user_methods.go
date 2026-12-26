package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalMethodDeclaration(node *ast.MethodStatement, env *object.Environment) object.Object {
	if node.ResolvedBinding==0 || node.ReceiverLayout==nil {
		return newError("method declarations require static checking")
	}
	binding := &ast.LetStatement{Name:node.Binding,Value:node.Function,ResolvedBinding:node.ResolvedBinding}
	value := declareFunction(binding,node.Function,env)
	if isEvaluationExit(value) {
		return value
	}
	fn,ok:=value.(*object.Function)
	if !ok || !env.RegisterNominalMethod(node.ReceiverLayout,node.Name.Literal,fn) {
		return newError("invalid checked nominal method registration")
	}
	return UNIT
}

func evalUserMethod(node *ast.CallExpression, receiver object.Object, env *object.Environment) object.Object {
	value, ok := env.Get(node.ResolvedMethod)
	if !ok {
		return newError("checked method is not available")
	}
	fn, ok := value.(*object.Function)
	if !ok {return newError("invalid checked method binding")}
	return applyUserMethod(node,receiver,fn,env)
}

// Only lowered, checked constraint calls may use this registry. No
// ordinary receiver lookup or global free-function fallback is introduced.
func evalConstrainedMethod(node *ast.CallExpression,field *ast.FieldExpression,receiver object.Object,env *object.Environment) object.Object {
	if packed,ok:=receiver.(*object.DynamicValue);ok {return evalDynamicMethod(node,field,packed,env)}
	if types.IntrinsicReceiver(types.MethodReceiver(node.CheckedSignature)) {
		return evalIntrinsicMember(node, field.Name.Literal, receiver, env)
	}
	fn,ok:=env.LookupNominalMethod(receiver,field.Name.Literal)
	if !ok {return newError("checked interface method %s is not available",field.Name.Literal)}
	return applyUserMethod(node,receiver,fn,env)
}

func applyUserMethod(node *ast.CallExpression,receiver object.Object,fn *object.Function,env *object.Environment) object.Object {
	specialized:=specializeCallable(fn,node.CheckedSignature,nil)
	if isEvaluationExit(specialized){return specialized}
	fn=specialized.(*object.Function)
	if len(fn.Parameters)==0 {
		return newError("invalid checked method binding")
	}
	args := evalArguments(node.Arguments,fn.Parameters[1:],env)
	if len(args)==1 && isEvaluationExit(args[0]) {
		return args[0]
	}
	args=append([]object.Object{receiver},args...)
	result := applyFunction(fn,args)
	if traceFunctionCall(fn,len(args)) {
		return withCallFrame(result,node)
	}
	return result
}
