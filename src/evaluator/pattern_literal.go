package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func matchLiteral(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	literal := eval(pattern.Literal, env)
	if isEvaluationExit(literal) {
		return false, literal
	}
	equal, err := object.EqualValues(value, literal)
	if err != nil {
		return false, newError("%s", err.Error())
	}
	return equal, nil
}
