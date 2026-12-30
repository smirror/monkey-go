package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// Unchecked calls must still respect a local function named after a type.
func evalTypeNameCall(name *ast.Identifier, node callSite, env *object.Environment) (object.Object, bool) {
	target, hint := types.SourceScalarConversion(name.Value)
	if target == nil && hint == "" {
		return nil, false
	}
	if visibleValue(name, env) {
		return nil, false
	}
	if hint != "" {
		return withErrorSpan(newError("%s", hint), name.Span()), true
	}
	return evalFixedConversion(node, target, env), true
}

func evalFixedConversion(node callSite, target *types.Type, env *object.Environment) object.Object {
	if len(node.Arguments) != 1 {
		return newError("invalid checked scalar conversion arity")
	}
	value := eval(node.Arguments[0], env)
	if isEvaluationExit(value) {
		return value
	}
	return node.intrinsic(func() object.Object { return builtin.ConvertScalar(target, value) })
}
