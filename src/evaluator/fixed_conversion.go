package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
)

func evalFixedConversion(node *ast.CallExpression,env *object.Environment) object.Object {
	if len(node.Arguments)!=1 {
		return newError("invalid checked scalar conversion arity")
	}
	value:=eval(node.Arguments[0],env)
	if isEvaluationExit(value) {
		return value
	}
	return builtin.ConvertScalar(node.ConversionTarget,value)
}
