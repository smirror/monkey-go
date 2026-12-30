package object

import (
	"cmp"
	"math"
)

// CompareNumbers compares finite Integer/Float operands without rounding an
// Integer to binary64. Callers must validate the numeric types and finiteness.
func CompareNumbers(left, right Object) int {
	if wideInteger(left) || wideInteger(right) {
		return compareWideNumbers(left, right)
	}
	if l, ok := IntegerNumber(left); ok {
		if r, ok := IntegerNumber(right); ok {
			return cmp.Compare(l, r)
		}
		r, _ := FloatingNumber(right)
		return compareIntFloat(l, r)
	}
	l, _ := FloatingNumber(left)
	if r, ok := IntegerNumber(right); ok {
		return -compareIntFloat(r, l)
	}
	r, _ := FloatingNumber(right)
	return cmp.Compare(l, r)
}

// Avoid rounding the integer to float64 before comparing. Converting a
// finite float to int64 is safe only in [-2^63, 2^63).
func compareIntFloat(i int64, f float64) int {
	if f >= 0x1p63 {
		return -1
	}
	if f < -0x1p63 {
		return 1
	}
	truncated := int64(f)
	if i < truncated {
		return -1
	}
	if i > truncated {
		return 1
	}
	if f > math.Trunc(f) {
		return -1
	}
	if f < math.Trunc(f) {
		return 1
	}
	return 0
}

func wideInteger(value Object) bool {
	v, ok := value.(*FixedInteger)
	if !ok {
		return false
	}
	_, fits := v.value.Int64()
	return !fits
}

func compareWideNumbers(left, right Object) int {
	if l, ok := FixedIntegerNumber(left); ok {
		if r, ok := FixedIntegerNumber(right); ok {
			return l.Cmp(r)
		}
		f, _ := FloatingNumber(right)
		return l.CmpFloat64(f)
	}
	f, _ := FloatingNumber(left)
	r, _ := FixedIntegerNumber(right)
	return -r.CmpFloat64(f)
}
