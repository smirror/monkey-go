package builtin

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func unaryMath(name string, op func(float64) float64) StandardFunction {
	return primitive("std:math", name, func(args ...object.Object) object.Object {
		v, ok := args[0].(*object.Float)
		if !ok {
			return runtimeError("%s requires f64", name)
		}
		if !object.FiniteNumber(v) {
			return dataError("non_finite")
		}
		return mathResult(op(v.Value))
	}, resultOf(types.F64), types.F64)
}

func naturalLog(x float64) float64 {
	if x <= 0 {
		return math.NaN()
	}
	return math.Log(x)
}

func mathPow(args ...object.Object) object.Object {
	x, xok := args[0].(*object.Float)
	y, yok := args[1].(*object.Float)
	if !xok || !yok {
		return runtimeError("pow requires two f64 arguments")
	}
	if !object.FiniteNumber(x) || !object.FiniteNumber(y) {
		return dataError("non_finite")
	}
	if x.Value == 0 && y.Value < 0 {
		return dataError("domain")
	}
	return mathResult(math.Pow(x.Value, y.Value))
}

func mathResult(v float64) object.Object {
	if math.IsNaN(v) {
		return dataError("domain")
	}
	if math.IsInf(v, 0) {
		return dataError("overflow")
	}
	return Ok(&object.Float{Value: v})
}
