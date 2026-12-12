package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalDestructure(node *ast.DestructureStatement, env *object.Environment) object.Object {
	if node.Annotation != nil {
		return unsupportedAnnotation(node.Annotation)
	}
	value := eval(node.Value, env)
	if isEvaluationExit(value) {
		return value
	}
	// Reuse pattern matching in a private scope. No bindings are installed
	// in the caller until every nested shape has matched.
	local := object.NewEnclosedEnvironment(env)
	matched, failure := matchArmValue(node.Pattern, value, local)
	if failure != nil {
		return failure
	}
	if !matched {
		if node.Pattern.Kind==ast.StructPattern{return newError("struct destructuring pattern does not match value")}
		return newError("tuple destructuring pattern does not match value")
	}
	installDestructuredBindings(node, local, env)
	return value
}

func installDestructuredBindings(node *ast.DestructureStatement, local, env *object.Environment) {
	for _, binder := range node.Pattern.Binders() {
		symbol := binder.Symbol()
		value, _ := local.GetSymbol(symbol) // matchArmValue has installed every binder
		env.DeclareResolvedSymbol(symbol, value, node.Mutable, node.ResolvedBindings[symbol])
	}
}
