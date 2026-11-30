package object

import (
	"math"
	"testing"
)

func TestNumericOrder(t *testing.T) {
	for _, tc := range []struct {
		left, right Object
		want        int
	}{
		{&Integer{Value: math.MinInt64}, &Integer{Value: math.MaxInt64}, -1},
		{&Integer{Value: 1}, &Integer{Value: 1}, 0},
		{&Integer{Value: 9007199254740993}, &Float{Value: 9007199254740992}, 1},
		{&Integer{Value: math.MaxInt64}, &Float{Value: 0x1p63}, -1},
		{&Integer{Value: math.MinInt64}, &Float{Value: -0x1p63}, 0},
		{&Integer{Value: math.MinInt64}, &Float{Value: math.Nextafter(-0x1p63, math.Inf(-1))}, 1},
		{&Integer{Value: 1}, &Float{Value: 1.5}, -1},
		{&Integer{Value: -1}, &Float{Value: -1.5}, 1},
		{&Integer{Value: 0}, &Float{Value: -math.SmallestNonzeroFloat64}, 1},
		{&Integer{Value: 0}, &Float{Value: math.SmallestNonzeroFloat64}, -1},
		{&Float{Value: 0.5}, &Float{Value: 1.5}, -1},
		{&Float{Value: math.Copysign(0, -1)}, &Float{}, 0},
	} {
		if got := CompareNumbers(tc.left, tc.right); got != tc.want {
			t.Fatalf("CompareNumbers(%s, %s) = %d, want %d", tc.left.Inspect(), tc.right.Inspect(), got, tc.want)
		}
		if got := CompareNumbers(tc.right, tc.left); got != -tc.want {
			t.Fatalf("reverse order = %d, want %d", got, -tc.want)
		}
	}
}
