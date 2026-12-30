package sequence

import (
	"math"
	"testing"
)

func TestSliceBoundsClipping(t *testing.T) {
	for _, tc := range []struct {
		length      int
		start, stop int64
		lo, hi      int
	}{
		{4, 1, 3, 1, 3},
		{4, -3, -1, 1, 3},
		{4, math.MinInt64, math.MaxInt64, 0, 4},
		{4, math.MaxInt64, math.MinInt64, 4, 4},
		{4, 3, 1, 3, 3},
		{0, math.MinInt64, math.MaxInt64, 0, 0},
	} {
		lo, hi := SliceBounds(tc.length, tc.start, tc.stop)
		if lo != tc.lo || hi != tc.hi {
			t.Fatalf("%+v: got %d:%d", tc, lo, hi)
		}
	}
}
