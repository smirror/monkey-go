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
	return bindDestructuredValue(node.Pattern, value, env, node.Mutable, node.ResolvedBindings)
}

func bindDestructuredValue(pattern *ast.Pattern, value object.Object, env *object.Environment, mutable bool, ids map[ast.Symbol]uint64) object.Object {
	// Reuse pattern matching in a private scope. No bindings are installed
	// in the caller until every nested shape has matched.
	local := object.NewEnclosedEnvironment(env)
	matched, failure := matchArmValue(pattern, value, local)
	if failure != nil {
		return failure
	}
	if !matched {
		if pattern.Kind == ast.StructPattern {
			return newError("struct destructuring pattern does not match value")
		}
		return newError("tuple destructuring pattern does not match value")
	}
	installDestructuredBindings(pattern, local, env, mutable, ids)
	return value
}

func installDestructuredBindings(pattern *ast.Pattern, local, env *object.Environment, mutable bool, ids map[ast.Symbol]uint64) {
	for _, binder := range pattern.Binders() {
		symbol := binder.Symbol()
		value, _ := local.GetSymbol(symbol) // matchArmValue has installed every binder
		env.DeclareResolvedSymbol(symbol, value, mutable, ids[symbol])
	}
}
