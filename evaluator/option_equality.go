package evaluator

import "monkey-go/object"

func evalEqualityExpression(operator string, left, right object.Object) object.Object {
	if left.Type() != right.Type() {
		return equalityResult(operator, false)
	}
	switch value := left.(type) {
	case *object.Option:
		return compareOptions(operator, value, right.(*object.Option))
	case *object.Result:
		return compareResults(operator, value, right.(*object.Result))
	default:
		return equalityResult(operator, objectsEqual(left, right))
	}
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

func compareResults(operator string, left, right *object.Result) object.Object {
	l, lSuccess := left.Get()
	r, rSuccess := right.Get()
	if lSuccess != rSuccess {
		return equalityResult(operator, false)
	}
	return evalInfixExpression(operator, l, r)
}
