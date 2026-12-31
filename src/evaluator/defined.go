package evaluator

import "monkey-go/src/object"

func wrapDefinedResult(value object.DefinedValue, result object.Object) object.Object {
	if isEvaluationExit(result) {
		return result
	}
	if _, ok := result.(*object.Boolean); ok {
		return result
	}
	out, ok := object.NewDefinedValue(value.DefinedType(), result)
	if !ok {
		return newError("invalid defined scalar result")
	}
	return out
}
