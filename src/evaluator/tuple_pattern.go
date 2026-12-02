package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

func matchTuple(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	tuple, ok := value.(*object.Tuple)
	if !ok || len(tuple.Elements) != len(pattern.Elements) {
		return false, nil
	}
	for i, element := range pattern.Elements {
		matched, failure := matchValue(element, tuple.Elements[i], env)
		if failure != nil {
			return false, failure
		}
		if !matched {
			return false, nil
		}
	}
	return true, nil
}
