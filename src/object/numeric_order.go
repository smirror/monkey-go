package object

import (
	"cmp"
	"math"
)

// CompareNumbers compares finite Integer/Float operands without rounding an
// Integer to binary64. Callers must validate the numeric types and finiteness.
func CompareNumbers(left, right Object) int {
	if integer, ok := left.(*Integer); ok {
		return compareIntegerToNumber(integer.Value, right)
	}
	if integer, ok := right.(*Integer); ok {
		return -compareIntFloat(integer.Value, left.(*Float).Value)
	}
	return cmp.Compare(left.(*Float).Value, right.(*Float).Value)
}

func compareIntegerToNumber(left int64, right Object) int {
	if integer, ok := right.(*Integer); ok {
		return cmp.Compare(left, integer.Value)
	}
	return compareIntFloat(left, right.(*Float).Value)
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
