package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func evalMatchGuard(guard ast.Expression, env *object.Environment) (bool, object.Object) {
	if guard == nil {
		return true, nil
	}
	value := eval(guard, env)
	if isEvaluationExit(value) {
		return false, value
	}
	flag, ok := value.(*object.Boolean)
	if !ok {
		return false, newError("match guard must be Bool")
	}
	return flag.Value, nil
}
