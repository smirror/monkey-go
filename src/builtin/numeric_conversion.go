package builtin

import (
	"errors"
	"math"
	"math/big"
	"monkey-go/src/object"
	"regexp"
	"strconv"
)

// Decimal strings accept an optional sign, digits, an optional fractional
// part, and an optional exponent. Go-specific hexadecimal, underscores,
// non-finite values and whitespace are deliberately not accepted.
var decimalFloat = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// numericConversion dispatches the supported input types once. Each target
// specifies its numeric construction, rounding, and string parsing rules.
type numericConversion struct {
	target   object.ObjectType
	integer  func(int64) object.Object
	floating func(float64) object.Object
	text     func(string) object.Object
}

var integerConversion = numericConversion{
	target:   object.INTEGER_OBJ,
	integer:  integerValue,
	floating: floatToInteger,
	text:     parseInteger,
}

var floatConversion = numericConversion{
	target:   object.FLOAT_OBJ,
	integer:  promoteInteger,
	floating: checkedFloat,
	text:     parseFloat,
}

func (c numericConversion) convert(value object.Object) object.Object {
	switch value := value.(type) {
	case *object.Integer:
		return c.integer(value.Value)
	case *object.Float:
		return c.floating(value.Value)
	case *object.FixedInteger:
		integer := value.BigValue()
		if c.target == object.INTEGER_OBJ {
			if !integer.IsInt64() {
				return runtimeError("integer conversion overflow")
			}
			return integerValue(integer.Int64())
		}
		f, _ := new(big.Float).SetInt(integer).Float64()
		return checkedFloat(f)
	case *object.Float32:
		return c.floating(float64(value.Value))
	case *object.Boolean:
		return c.integer(booleanInteger(value.Value))
	case *object.String:
		return c.text(value.Value)
	default:
		return unsupportedConversion(c.target, value)
	}
}

func integerValue(value int64) object.Object {
	return &object.Integer{Value: value}
}

func promoteInteger(value int64) object.Object {
	return checkedFloat(float64(value))
}

func booleanInteger(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func checkedFloat(value float64) object.Object {
	if !isFinite(value) {
		return runtimeError("non-finite float value")
	}
	return &object.Float{Value: value}
}

func floatToInteger(value float64) object.Object {
	if !isFinite(value) {
		return runtimeError("non-finite float value")
	}
	// The upper bound is exclusive: float64(MaxInt64) rounds to 2^63.
	if value < -0x1p63 || value >= 0x1p63 {
		return runtimeError("integer conversion overflow")
	}
	return integerValue(int64(value))
}

func parseInteger(text string) object.Object {
	value, err := strconv.ParseInt(text, 10, 64)
	if err == nil {
		return integerValue(value)
	}
	if errors.Is(err, strconv.ErrRange) {
		return runtimeError("integer conversion overflow")
	}
	return runtimeError("invalid integer string: %q", text)
}

func parseFloat(text string) object.Object {
	if !decimalFloat.MatchString(text) {
		return runtimeError("invalid float string: %q", text)
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return runtimeError("float conversion overflow")
	}
	return checkedFloat(value)
}
