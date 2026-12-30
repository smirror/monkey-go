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
		matched, failure := matchArmValue(arm.Pattern, subject, local)
		if failure != nil {
			return failure
		}
		if !matched {
			continue
		}
		matched, failure = evalMatchGuard(arm.Guard, local)
		if failure != nil {
			return failure
		}
		if matched {
			return eval(arm.Body, local)
		}
	}
	return newError("non-exhaustive match")
}

func matchValue(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	switch pattern.Kind {
	case ast.WildcardPattern:
		return true, nil
	case ast.BindingPattern:
		env.DeclareSymbol(pattern.Name.Symbol(), value, false)
		return true, nil
	case ast.NonePattern, ast.SomePattern:
		return matchOption(pattern, value, env)
	case ast.OkPattern, ast.ErrPattern:
		return matchResult(pattern, value, env)
	case ast.LiteralPattern:
		return matchLiteral(pattern, value, env)
	case ast.TuplePattern:
		return matchTuple(pattern, value, env)
	case ast.EnumPattern:
		return matchEnum(pattern, value, env)
	case ast.StructPattern:
		return matchStruct(pattern, value, env)
	default:
		return false, nil
	}
}

func matchOption(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	option, ok := value.(*object.Option)
	if !ok {
		return false, nil
	}
	payload, present := option.Get()
	if pattern.Kind == ast.NonePattern {
		return !present, nil
	}
	if !present {
		return false, nil
	}
	return matchValue(pattern.Payload, payload, env)
}

func matchResult(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	result, ok := value.(*object.Result)
	if !ok {
		return false, nil
	}
	payload, success := result.Get()
	if success != (pattern.Kind == ast.OkPattern) {
		return false, nil
	}
	return matchValue(pattern.Payload, payload, env)
}
