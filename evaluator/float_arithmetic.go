package evaluator

import (
	"math"
	"monkey-go/object"
)

func usesFloatArithmetic(left, right object.Object) bool {
	l, r := left.Type(), right.Type()
	if !isNumericType(l) || !isNumericType(r) {
		return false
	}
	return l == object.FLOAT_OBJ || r == object.FLOAT_OBJ
}

func isNumericType(kind object.ObjectType) bool {
	return kind == object.INTEGER_OBJ || kind == object.FLOAT_OBJ
}

func numericFloat(value object.Object) float64 {
	if integer, ok := value.(*object.Integer); ok {
		return float64(integer.Value)
	}
	return value.(*object.Float).Value
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func finiteFloat(value float64) object.Object {
	if !isFinite(value) {
		return newError("non-finite float value")
	}
	return &object.Float{Value: value}
}

// Integers are always finite; only host-supplied Float values need validation.
func isFiniteNumber(value object.Object) bool {
	if floating, ok := value.(*object.Float); ok {
		return isFinite(floating.Value)
	}
	return true
}

func evalFloatInfixExpression(operator string, left, right object.Object) object.Object {
	if !isFiniteNumber(left) || !isFiniteNumber(right) {
		return newError("non-finite float value")
	}
	switch operator {
	case "==", "!=", "<", ">", "<=", ">=":
		return evalNumericComparison(operator, compareNumbers(left, right))
	default:
		return evalFloatArithmetic(operator, left, right)
	}
}

func evalFloatArithmetic(operator string, left, right object.Object) object.Object {
	l, r := numericFloat(left), numericFloat(right)
	switch operator {
	case "+":
		return finiteFloat(l + r)
	case "-":
		return finiteFloat(l - r)
	case "*":
		return finiteFloat(l * r)
	case "/":
		return evalFloatDivide(l, r)
	default:
		return newError("unknown operator: %s %s %s", left.Type(), operator, right.Type())
	}
}

func evalFloatDivide(left, right float64) object.Object {
	if right == 0 {
		return newError("division by zero")
	}
	return finiteFloat(left / right)
}

func evalNumericComparison(operator string, order int) object.Object {
	switch operator {
	case "==":
		return nativeBoolToBooleanObject(order == 0)
	case "!=":
		return nativeBoolToBooleanObject(order != 0)
	case "<":
		return nativeBoolToBooleanObject(order < 0)
	case ">":
		return nativeBoolToBooleanObject(order > 0)
	case "<=":
		return nativeBoolToBooleanObject(order <= 0)
	default:
		return nativeBoolToBooleanObject(order >= 0)
	}
}

// Both operands are finite and at least one is a Float.
func compareNumbers(left, right object.Object) int {
	if i, ok := left.(*object.Integer); ok {
		return compareIntFloat(i.Value, right.(*object.Float).Value)
	}
	if i, ok := right.(*object.Integer); ok {
		return -compareIntFloat(i.Value, left.(*object.Float).Value)
	}
	l, r := left.(*object.Float).Value, right.(*object.Float).Value
	if l < r {
		return -1
	}
	if l > r {
		return 1
	}
	return 0
}

// Avoid rounding the integer to float64 before comparing. Converting a
// finite float to int64 is safe only in [-2^63, 2^63).
func compareIntFloat(i int64, f float64) int {
	if f >= 0x1p63 {
		return -1
	}
	if f < -0x1p63 {
		return 1
	}
	truncated := int64(f)
	if i < truncated {
		return -1
	}
	if i > truncated {
		return 1
	}
	if f > math.Trunc(f) {
		return -1
	}
	if f < math.Trunc(f) {
		return 1
	}
	return 0
}
