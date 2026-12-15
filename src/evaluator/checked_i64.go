package evaluator

import "math"

// Shared by scalar arithmetic and unboxed accumulators.
func checkedAdd(left, right int64) (int64, bool) {
	if right > 0 && left > math.MaxInt64-right {
		return 0, false
	}
	if right < 0 && left < math.MinInt64-right {
		return 0, false
	}
	return left + right, true
}

func checkedMultiply(left, right int64) (int64, bool) {
	if left == math.MinInt64 && right == -1 {
		return 0, false
	}
	if right == math.MinInt64 && left == -1 {
		return 0, false
	}
	product := left * right
	return product, right == 0 || product/right == left
}
