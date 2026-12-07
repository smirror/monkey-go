package types

import "math"

func FixedNumeric(t *Type) bool {
	return Equal(t,I32) || Equal(t,U8) || Equal(t,U32) || Equal(t,F32)
}

// IntegerFits is shared by literal checking, conversion, and arithmetic.
func IntegerFits(t *Type, value int64) bool {
	switch t.ID() {
	case I64.ID():
		return true
	case I32.ID():
		return value >= math.MinInt32 && value <= math.MaxInt32
	case U8.ID():
		return value >= 0 && value <= math.MaxUint8
	case U32.ID():
		return value >= 0 && value <= math.MaxUint32
	default:
		return false
	}
}
