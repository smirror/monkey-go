package evaluator

import "monkey-go/object"

func evalEqualityExpression(operator string, left, right object.Object) object.Object {
	if left.Type() == object.OPTION_OBJ && right.Type() == object.OPTION_OBJ {
		return compareOptions(operator, left.(*object.Option), right.(*object.Option))
	}
	return equalityResult(operator, objectsEqual(left, right))
}

func equalityResult(operator string, equal bool) object.Object {
	return nativeBoolToBooleanObject(equal == (operator == "=="))
}

func compareOptions(operator string, left, right *object.Option) object.Object {
	l, lPresent := left.Get()
	r, rPresent := right.Get()
	if !lPresent || !rPresent {
		return equalityResult(operator, lPresent == rPresent)
	}
	// Reuse normal equality, including mixed numeric comparisons and nested
	// Options, without introducing structural equality for reference values.
	return evalInfixExpression(operator, l, r)
}
