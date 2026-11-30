package builtin

import (
	"errors"
	"math"
	"monkey-go/object"
	"regexp"
	"strconv"
)

// Decimal strings accept an optional sign, digits, an optional fractional
// part, and an optional exponent. Go-specific hexadecimal, underscores,
// non-finite values and whitespace are deliberately not accepted.
var decimalFloat = regexp.MustCompile("^[+-]?[0-9]+(\\.[0-9]+)?([eE][+-]?[0-9]+)?$")

func toInteger(value object.Object) object.Object {
	switch value := value.(type) {
	case *object.Integer:
		return value
	case *object.Float:
		return floatToInteger(value.Value)
	case *object.Boolean:
		return &object.Integer{Value: booleanInteger(value.Value)}
	case *object.String:
		return parseInteger(value.Value)
	default:
		return unsupportedConversion(object.INTEGER_OBJ, value)
	}
}

func toFloat(value object.Object) object.Object {
	switch value := value.(type) {
	case *object.Float:
		return checkedFloat(value.Value)
	case *object.Integer:
		return checkedFloat(float64(value.Value))
	case *object.Boolean:
		return checkedFloat(float64(booleanInteger(value.Value)))
	case *object.String:
		return parseFloat(value.Value)
	default:
		return unsupportedConversion(object.FLOAT_OBJ, value)
	}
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
		return conversionError("non-finite float value")
	}
	return &object.Float{Value: value}
}

func floatToInteger(value float64) object.Object {
	if !isFinite(value) {
		return conversionError("non-finite float value")
	}
	// The upper bound is exclusive: float64(MaxInt64) rounds to 2^63.
	if value < -0x1p63 || value >= 0x1p63 {
		return conversionError("integer conversion overflow")
	}
	return &object.Integer{Value: int64(value)}
}

func parseInteger(text string) object.Object {
	value, err := strconv.ParseInt(text, 10, 64)
	if err == nil {
		return &object.Integer{Value: value}
	}
	if errors.Is(err, strconv.ErrRange) {
		return conversionError("integer conversion overflow")
	}
	return conversionError("invalid integer string: %q", text)
}

func parseFloat(text string) object.Object {
	if !decimalFloat.MatchString(text) {
		return conversionError("invalid float string: %q", text)
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return conversionError("float conversion overflow")
	}
	return checkedFloat(value)
}
