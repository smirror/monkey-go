package evaluator

import (
	"math"
	"monkey-go/src/object"
)

// Arithmetic overflows are Monkey errors, not wrapped two's-complement values.
// This keeps results deterministic across the Interpreter and a future VM.
func integerOverflow(operator string, left, right int64) object.Object {
	return newError("integer overflow: %d %s %d", left, operator, right)
}

func evalIntegerAdd(left, right int64) object.Object {
	result, ok := checkedAdd(left, right)
	if !ok {
		return integerOverflow("+", left, right)
	}
	return &object.Integer{Value: result}
}

func checkedAdd(left, right int64) (int64, bool) {
	if right > 0 && left > math.MaxInt64-right {
		return 0, false
	}
	if right < 0 && left < math.MinInt64-right {
		return 0, false
	}
	return left + right, true
}

func evalIntegerSubtract(left, right int64) object.Object {
	if right < 0 && left > math.MaxInt64+right {
		return integerOverflow("-", left, right)
	}
	if right > 0 && left < math.MinInt64+right {
		return integerOverflow("-", left, right)
	}
	return &object.Integer{Value: left - right}
}

func evalIntegerMultiply(left, right int64) object.Object {
	result, ok := checkedMultiply(left, right)
	if !ok {
		return integerOverflow("*", left, right)
	}
	return &object.Integer{Value: result}
}

func checkedMultiply(left, right int64) (int64, bool) {
	if left == math.MinInt64 && right == -1 {
		return 0, false
	}
	if right == math.MinInt64 && left == -1 {
		return 0, false
	}
	result := left * right
	if right != 0 && result/right != left {
		return 0, false
	}
	return result, true
}

func evalIntegerDivide(left, right int64) object.Object {
	if right == 0 {
		return newError("division by zero")
	}
	if left == math.MinInt64 && right == -1 {
		return integerOverflow("/", left, right)
	}
	return &object.Integer{Value: left / right}
}

func evalIntegerNegate(value int64) object.Object {
	if value == math.MinInt64 {
		return newError("integer overflow in negation: %d", value)
	}
	return &object.Integer{Value: -value}
}

// Remainders follow division truncated toward zero, so a nonzero result has
// the dividend's sign. Go also defines MinInt64 % -1 as zero without overflow.
func evalIntegerModulo(left, right int64) object.Object {
	if right == 0 {
		return newError("modulo by zero")
	}
	return &object.Integer{Value: left % right}
}
