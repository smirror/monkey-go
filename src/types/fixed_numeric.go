package types

import (
	"math/big"
	"monkey-go/src/fixedint"
)

// FixedNumeric denotes implemented non-default numeric widths.
func FixedNumeric(t *Type) bool {
	return supportedInteger(t) && !Equal(t, I64) || Equal(t, F32)
}

func supportedInteger(t *Type) bool {
	if t.Kind() != Integer {
		return false
	}
	switch t.NumericWidth() {
	case 8, 16, 32, 64, 128:
		return true
	default:
		return false
	}
}

// IntegerFitsValue is the single width rule for literals, conversions,
// and arithmetic. No narrowing or two's-complement wrapping occurs.
func IntegerFitsValue(t *Type, value fixedint.Value) bool {
	return supportedInteger(t) && value.Fits(t.NumericWidth(), t.Signed())
}

func IntegerFitsBig(t *Type, value *big.Int) bool {
	n, ok := fixedint.FromBig(value)
	return ok && IntegerFitsValue(t, n)
}

func IntegerFits(t *Type, value int64) bool {
	return IntegerFitsValue(t, fixedint.FromInt64(value))
}
