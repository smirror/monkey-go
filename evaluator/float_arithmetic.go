package evaluator

import (
	"math"
	"monkey-go/object"
)

func usesFloatArithmetic(left, right object.Object) bool {
	l, r := left.Type(), right.Type()
	return l == object.FLOAT_OBJ && (r == object.FLOAT_OBJ || r == object.INTEGER_OBJ) ||
		r == object.FLOAT_OBJ && l == object.INTEGER_OBJ
}

func numericFloat(value object.Object) float64 {
	switch value := value.(type) {
	case *object.Integer:
		return float64(value.Value)
	case *object.Float:
		return value.Value
	default:
		panic("numericFloat requires a number")
	}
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

func evalFloatInfixExpression(operator string, left, right object.Object) object.Object {
	l, r := numericFloat(left), numericFloat(right)
	if !isFinite(l) || !isFinite(r) {
		return newError("non-finite float value")
	}
	switch operator {
	case "+":
		return finiteFloat(l + r)
	case "-":
		return finiteFloat(l - r)
	case "*":
		return finiteFloat(l * r)
	case "/":
		if r == 0 {
			return newError("division by zero")
		}
		return finiteFloat(l / r)
	case "==", "!=", "<", ">", "<=", ">=":
		return evalNumericComparison(operator, compareNumbers(left, right))
	default:
		return newError("unknown operator: %s %s %s", left.Type(), operator, right.Type())
	}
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
