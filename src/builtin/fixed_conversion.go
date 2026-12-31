package builtin

import (
	"math"
	"math/big"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"regexp"
	"strconv"
	"strings"
)

var decimalInteger = regexp.MustCompile(`^[+-]?[0-9]+$`)

// ConvertFixed implements non-default-width Type(value). All integer targets share
// checked range semantics, including u64 and signed/unsigned 128 bits.
func ConvertFixed(target *types.Type, value object.Object) object.Object {
	if !types.FixedNumeric(target) {
		return runtimeError("invalid fixed numeric conversion target")
	}
	if types.Equal(target, types.F32) {
		return convertFloat32(value)
	}
	integer, failure := conversionInteger(value, target)
	if failure != nil {
		return failure
	}
	out, ok := object.NewFixedIntegerBig(target, integer)
	if !ok {
		return runtimeError("integer conversion overflow for %s", target)
	}
	return out
}

func conversionInteger(value object.Object, target *types.Type) (*big.Int, *object.Error) {
	if integer, ok := object.BigIntegerNumber(value); ok {
		return integer, nil
	}
	if f, ok := object.FloatingNumber(value); ok {
		if !isFinite(f) {
			return nil, runtimeError("non-finite float value")
		}
		// big.Float.Int truncates toward zero, even outside i64.
		integer, _ := new(big.Float).SetFloat64(f).Int(nil)
		return integer, nil
	}
	switch v := value.(type) {
	case *object.Boolean:
		return big.NewInt(booleanInteger(v.Value)), nil
	case *object.String:
		return parseFixedInteger(v.Value, target)
	default:
		return nil, runtimeError("cannot convert %s to %s", value.Type(), target)
	}
}

func parseFixedInteger(text string, target *types.Type) (*big.Int, *object.Error) {
	if !decimalInteger.MatchString(text) {
		return nil, runtimeError("invalid integer string: %q", text)
	}
	negative := strings.HasPrefix(text, "-")
	digits := strings.TrimLeft(strings.TrimPrefix(strings.TrimPrefix(text, "-"), "+"), "0")
	if digits == "" {
		return new(big.Int), nil
	}
	// 2^128-1 has 39 decimal digits. Avoid allocating unbounded big.Ints
	// for large input strings while allowing arbitrary leading zeroes.
	if len(digits) > 39 {
		return nil, runtimeError("integer conversion overflow for %s", target)
	}
	integer, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return nil, runtimeError("invalid integer string: %q", text)
	}
	if negative {
		integer.Neg(integer)
	}
	return integer, nil
}

func convertFloat32(value object.Object) object.Object {
	if integer, ok := object.BigIntegerNumber(value); ok {
		f, _ := new(big.Float).SetInt(integer).Float32()
		return finiteFloat32Conversion(f)
	}
	var f float32
	switch v := value.(type) {
	case *object.Float:
		f = float32(v.Value)
	case *object.Float32:
		f = v.Value
	case *object.Boolean:
		f = float32(booleanInteger(v.Value))
	case *object.String:
		if !decimalFloat.MatchString(v.Value) {
			return runtimeError("invalid float string: %q", v.Value)
		}
		parsed, err := strconv.ParseFloat(v.Value, 32)
		if err != nil {
			return runtimeError("float conversion overflow for f32")
		}
		f = float32(parsed)
	default:
		return unsupportedConversion("F32", value)
	}
	return finiteFloat32Conversion(f)
}

func finiteFloat32Conversion(f float32) object.Object {
	if math.IsInf(float64(f), 0) || math.IsNaN(float64(f)) {
		return runtimeError("non-finite float value for f32")
	}
	return &object.Float32{Value: f}
}
