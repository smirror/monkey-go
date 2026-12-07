package builtin

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strconv"
)

// ConvertFixed implements the explicit Type.from(value) operation. Integer
// conversions truncate finite floating inputs toward zero, then range check.
// Decimal string-to-f32 parsing rounds directly to binary32.
func ConvertFixed(target *types.Type,value object.Object) object.Object {
	if !types.FixedNumeric(target) {
		return runtimeError("invalid fixed numeric conversion target")
	}
	if types.Equal(target,types.F32) {
		return convertFloat32(value)
	}
	var integer int64
	switch v:=value.(type) {
	case *object.Integer:
		integer=v.Value
	case *object.FixedInteger:
		integer=v.Value()
	case *object.Boolean:
		integer=booleanInteger(v.Value)
	case *object.String:
		return narrowIntegerResult(target,parseInteger(v.Value))
	case *object.Float:
		return narrowIntegerResult(target,floatToInteger(v.Value))
	case *object.Float32:
		return narrowIntegerResult(target,floatToInteger(float64(v.Value)))
	default:
		return unsupportedConversion(object.ObjectType(target.String()),value)
	}
	return narrowInteger(target,integer)
}

func narrowIntegerResult(target *types.Type,value object.Object) object.Object {
	if integer,ok:=value.(*object.Integer);ok {
		return narrowInteger(target,integer.Value)
	}
	return value
}

func narrowInteger(target *types.Type,value int64) object.Object {
	out,ok:=object.NewFixedInteger(target,value)
	if !ok {
		return runtimeError("integer conversion overflow for %s",target)
	}
	return out
}

func convertFloat32(value object.Object) object.Object {
	var f float32
	switch v:=value.(type) {
	case *object.Integer:
		f=float32(v.Value)
	case *object.FixedInteger:
		f=float32(v.Value())
	case *object.Float:
		f=float32(v.Value)
	case *object.Float32:
		f=v.Value
	case *object.Boolean:
		f=float32(booleanInteger(v.Value))
	case *object.String:
		if !decimalFloat.MatchString(v.Value) {
			return runtimeError("invalid float string: %q",v.Value)
		}
		parsed,err:=strconv.ParseFloat(v.Value,32)
		if err!=nil {
			return runtimeError("float conversion overflow for f32")
		}
		f=float32(parsed)
	default:
		return unsupportedConversion("F32",value)
	}
	if math.IsInf(float64(f),0) || math.IsNaN(float64(f)) {
		return runtimeError("non-finite float value for f32")
	}
	return &object.Float32{Value:f}
}
