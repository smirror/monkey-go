package object

import (
	"cmp"
	"math"
)

// CompareNumbers compares finite Integer/Float operands without rounding an
// Integer to binary64. Callers must validate the numeric types and finiteness.
func CompareNumbers(left, right Object) int {
	if l, ok := IntegerNumber(left); ok {
		if r, ok := IntegerNumber(right); ok {
			return cmp.Compare(l,r)
		}
		r,_ := FloatingNumber(right)
		return compareIntFloat(l,r)
	}
	l,_ := FloatingNumber(left)
	if r,ok := IntegerNumber(right); ok {
		return -compareIntFloat(r,l)
	}
	r,_ := FloatingNumber(right)
	return cmp.Compare(l,r)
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
