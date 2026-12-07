package evaluator

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func fixedOperand(value object.Object) bool {
	return types.FixedNumeric(object.NumberDescriptor(value))
}

func evalFixedBinary(operator string,left,right object.Object) object.Object {
	l,r:=object.NumberDescriptor(left),object.NumberDescriptor(right)
	op,err:=types.Binary(operator,l,r)
	if err!=nil || l==nil || r==nil {
		return newError("operator %s is not defined for %s and %s",operator,left.Type(),right.Type())
	}
	if !object.FiniteNumber(left) || !object.FiniteNumber(right) {
		return newError("non-finite float value")
	}
	if op.Evaluation==types.ExactNumericComparison {
		return evalNumericComparison(operator,object.CompareNumbers(left,right))
	}
	if types.Equal(op.Result,types.F32) {
		return evalFloat32Arithmetic(operator,left.(*object.Float32).Value,right.(*object.Float32).Value)
	}
	a,_:=object.IntegerNumber(left)
	b,_:=object.IntegerNumber(right)
	// All supported narrow integers fit int64. Existing checked integer
	// operators also catch the u32 multiplication that exceeds int64.
	value:=evalIntegerInfixExpression(operator,&object.Integer{Value:a},&object.Integer{Value:b})
	if integer,ok:=value.(*object.Integer);ok {
		return checkedFixedInteger(op.Result,integer.Value)
	}
	return value
}

func checkedFixedInteger(typ *types.Type,value int64) object.Object {
	out,ok:=object.NewFixedInteger(typ,value)
	if !ok {
		return newError("integer overflow for %s",typ)
	}
	return out
}

func evalFixedNegation(value object.Object) object.Object {
	typ:=object.NumberDescriptor(value)
	if _,err:=types.Unary("-",typ);err!=nil {
		return newError("operator - is not defined for %s",typ)
	}
	if integer,ok:=object.IntegerNumber(value);ok {
		return checkedFixedInteger(typ,-integer)
	}
	return checkedFloat32(-value.(*object.Float32).Value)
}

func checkedFloat32(value float32) object.Object {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value),0) {
		return newError("non-finite float value for f32")
	}
	return &object.Float32{Value:value}
}

func evalFloat32Arithmetic(operator string,left,right float32) object.Object {
	switch operator {
	case "+":
		return checkedFloat32(float32(left+right))
	case "-":
		return checkedFloat32(float32(left-right))
	case "*":
		return checkedFloat32(float32(left*right))
	case "/":
		if right==0 {
			return newError("division by zero")
		}
		return checkedFloat32(float32(left/right))
	default:
		return newError("operator %s is not defined for f32",operator)
	}
}
