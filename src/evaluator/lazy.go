package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

// deferredArgument is an internal call-by-name binding. It captures the
// argument's expression and caller environment, not its value. It is forced
// only through identifier lookup and never exposed as a Monkey value.
type deferredArgument struct {
	expression ast.Expression
	env        *object.Environment
}

func (a *deferredArgument) Type() object.ObjectType { return "DEFERRED_ARGUMENT" }
func (a *deferredArgument) Inspect() string         { return "<deferred argument>" }

func (a *deferredArgument) force() object.Object {
	// Like an implicit zero-argument function, a delayed computation has its
	// own control-flow boundary. Do not let return/break/continue escape into
	// the function (or loop) that happens to force it.
	return unwrapReturnValue(Eval(a.expression, a.env))
}

// evalArguments preserves the left-to-right evaluation of strict arguments.
// Each by-name argument instead gets an independent, non-memoized binding.
// The bounds check preserves the existing arity/error handling for bad calls;
// arguments without a matching parameter retain eager evaluation.
func evalArguments(expressions []ast.Expression, parameters []*ast.Identifier, env *object.Environment) []object.Object {
	if len(expressions) == 0 {
		return nil
	}
	return appendArguments(make([]object.Object, 0, len(expressions)), expressions, parameters, env)
}

// The receiver is already evaluated. A control-flow exit replaces the whole
// argument list, including the receiver, just as in an ordinary call.
func memberArguments(receiver object.Object, expressions []ast.Expression, env *object.Environment) []object.Object {
	args := make([]object.Object, 1, 1+len(expressions))
	args[0] = receiver
	return appendArguments(args, expressions, nil, env)
}

func appendArguments(result []object.Object, expressions []ast.Expression, parameters []*ast.Identifier, env *object.Environment) []object.Object {
	for i, expression := range expressions {
		if i < len(parameters) && parameters[i].ByName {
			result = append(result, &deferredArgument{expression: expression, env: env.Capture()})
			continue
		}
		value := eval(expression, env)
		if isEvaluationExit(value) {
			return []object.Object{value}
		}
		result = append(result, value)
	}
	return result
}
