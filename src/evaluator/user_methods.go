package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalMethodDeclaration(node *ast.MethodStatement, env *object.Environment) object.Object {
	if node.ResolvedBinding==0 {
		return newError("method declarations require static checking")
	}
	binding := &ast.LetStatement{Name:node.Binding,Value:node.Function,ResolvedBinding:node.ResolvedBinding}
	value := declareFunction(binding,node.Function,env)
	if isEvaluationExit(value) {
		return value
	}
	return UNIT
}

func evalUserMethod(node *ast.CallExpression, receiver object.Object, env *object.Environment) object.Object {
	value, ok := env.Get(node.ResolvedMethod)
	if !ok {
		return newError("checked method is not available")
	}
	fn, ok := value.(*object.Function)
	if !ok || len(fn.Parameters)==0 {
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
