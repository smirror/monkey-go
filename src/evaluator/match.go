package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalMatchExpression(node *ast.MatchExpression, env *object.Environment) object.Object {
	subject := eval(node.Subject, env)
	if isEvaluationExit(subject) {
		return subject
	}
	for _, arm := range node.Arms {
		local := object.NewEnclosedEnvironment(env)
		if matchValue(arm.Pattern, subject, local) {
			return eval(arm.Body, local)
		}
	}
	return newError("non-exhaustive match")
}

func matchValue(pattern *ast.Pattern, value object.Object, env *object.Environment) bool {
	switch pattern.Kind {
	case ast.WildcardPattern:
		return true
	case ast.BindingPattern:
		env.DeclareSymbol(pattern.Name.Symbol(), value, false)
		return true
	case ast.NonePattern, ast.SomePattern:
		return matchOption(pattern, value, env)
	case ast.OkPattern, ast.ErrPattern:
		return matchResult(pattern, value, env)
	default:
		return false
	}
}

func matchOption(pattern *ast.Pattern, value object.Object, env *object.Environment) bool {
	option, ok := value.(*object.Option)
	if !ok {
		return false
	}
	payload, present := option.Get()
	if pattern.Kind == ast.NonePattern {
		return !present
	}
	return present && matchValue(pattern.Payload, payload, env)
}

func matchResult(pattern *ast.Pattern, value object.Object, env *object.Environment) bool {
	result, ok := value.(*object.Result)
	if !ok {
		return false
	}
	payload, success := result.Get()
	if success != (pattern.Kind == ast.OkPattern) {
		return false
	}
	return matchValue(pattern.Payload, payload, env)
}
