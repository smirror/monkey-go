package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
)

func visibleValue(name *ast.Identifier, env *object.Environment) bool {
	if _, ok := env.GetSymbol(name.Symbol()); ok {
		return true
	}
	_, ok := env.LookupBuiltin(name.Value)
	return ok
}

// In unchecked execution, only bare builtin constructor qualifiers are available.
// A visible value retains ordinary member resolution.
func uncheckedConstructor(field *ast.FieldExpression, env *object.Environment) string {
	name, ok := field.Left.(*ast.Identifier)
	if !ok || visibleValue(name, env) {
		return ""
	}
	return ast.BuiltinConstructor(field)
}

func (node callSite) evalBuiltinConstructor(name string, env *object.Environment) object.Object {
	values := evalArguments(node.Arguments, nil, env)
	if len(values) == 1 && isEvaluationExit(values[0]) {
		return values[0]
	}
	return node.intrinsic(func() object.Object { return applyBuiltinConstructor(name, values) })
}

func applyBuiltinConstructor(name string, values []object.Object) object.Object {
	if name == "Iterator.unfold" {
		return builtin.Unfold(resolveCallback, values...)
	}
	fn, ok := builtins[name]
	if !ok {
		return newError("invalid checked constructor")
	}
	return fn.Fn(values...)
}
