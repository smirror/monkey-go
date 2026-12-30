package evaluator

import (
	"math"
	"monkey-go/src/fixedint"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func fixedOperand(value object.Object) bool {
	return types.FixedNumeric(object.NumberDescriptor(value))
}

func evalFixedBinary(operator string, left, right object.Object) object.Object {
	l, r := object.NumberDescriptor(left), object.NumberDescriptor(right)
	op, err := types.Binary(operator, l, r)
	if err != nil || l == nil || r == nil {
		return newError("operator %s is not defined for %s and %s", operator, left.Type(), right.Type())
	}
	if !object.FiniteNumber(left) || !object.FiniteNumber(right) {
		return newError("non-finite float value")
	}
	if op.Evaluation == types.ExactNumericComparison {
		return evalNumericComparison(operator, object.CompareNumbers(left, right))
	}
	if types.Equal(op.Result, types.F32) {
		return evalFloat32Arithmetic(operator, left.(*object.Float32).Value, right.(*object.Float32).Value)
	}
	a, _ := object.FixedIntegerNumber(left)
	b, _ := object.FixedIntegerNumber(right)
	return evalFixedIntegerArithmetic(operator, op.Result, a, b)
}

func evalFixedIntegerArithmetic(operator string, typ *types.Type, left, right fixedint.Value) object.Object {
	var value fixedint.Value
	var ok bool
	switch operator {
	case "+":
		value, ok = left.Add(right)
	case "-":
		value, ok = left.Sub(right)
	case "*":
		value, ok = left.Mul(right)
	case "/", "%":
		q, r, valid := left.QuoRem(right)
		if !valid {
			if operator == "%" {
				return newError("modulo by zero")
			}
			return newError("division by zero")
		}
		value, ok = q, true
		if operator == "%" {
			value = r
		}
	default:
		return newError("operator %s is not defined for %s", operator, typ)
	}
	if !ok {
		return newError("integer overflow for %s", typ)
	}
	return checkedFixedInteger(typ, value)
}

func checkedFixedInteger(typ *types.Type, value fixedint.Value) object.Object {
	out, ok := object.NewFixedIntegerValue(typ, value)
	if !ok {
		return newError("integer overflow for %s", typ)
	}
	return out
}

func evalFixedNegation(value object.Object) object.Object {
	typ := object.NumberDescriptor(value)
	if _, err := types.Unary("-", typ); err != nil {
		return newError("operator - is not defined for %s", typ)
	}
	if integer, ok := object.FixedIntegerNumber(value); ok {
		return checkedFixedInteger(typ, integer.Neg())
	}
	return checkedFloat32(-value.(*object.Float32).Value)
}

func checkedFloat32(value float32) object.Object {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
		return newError("non-finite float value for f32")
	}
	return &object.Float32{Value: value}
}

func evalFloat32Arithmetic(operator string, left, right float32) object.Object {
	switch operator {
	case "+":
		return checkedFloat32(float32(left + right))
	case "-":
		return checkedFloat32(float32(left - right))
	case "*":
		return checkedFloat32(float32(left * right))
	case "/":
		if right == 0 {
			return newError("division by zero")
		}
		return checkedFloat32(float32(left / right))
	default:
		return newError("operator %s is not defined for f32", operator)
	}
}
