package evaluator

import "monkey-go/object"

func evalEqualityExpression(operator string, left, right object.Object) object.Object {
	equal, err := object.EqualValues(left, right)
	if err != nil {
		return newError("%s", err.Error())
	}
	return nativeBoolToBooleanObject(equal == (operator == "=="))
}
