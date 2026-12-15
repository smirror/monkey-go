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
	name, args := ast.MemberTypeQualifier(field)
	if name == nil || len(args) != 0 || visibleValue(name, env) {
		return ""
	}
	return ast.BuiltinConstructor(field)
}

func evalBuiltinConstructor(name string, args []ast.Expression, env *object.Environment) object.Object {
	values := evalArguments(args, nil, env)
	if len(values) == 1 && isEvaluationExit(values[0]) {
		return values[0]
	}
	if name == "Iterator.unfold" {
		return builtin.Unfold(resolveCallback, values...)
	}
	fn, ok := builtins[name]
	if !ok {
		return newError("invalid checked constructor")
	}
	return fn.Fn(values...)
}
