package sequence

import (
	"math"
	"testing"
)

func TestPositionalIndexBounds(t *testing.T) {
	for _, tc := range []struct {
		index   int64
		want    int
		present bool
	}{
		{0, 0, true}, {1, 42, true}, {-1, 42, true}, {-2, 0, true},
		{-3, 0, false}, {2, 0, false},
		{math.MinInt64, 0, false}, {math.MaxInt64, 0, false},
	} {
		got, present := At([]int{0, 42}, tc.index)
		if present != tc.present {
			t.Fatalf("index %d: presence %v", tc.index, present)
		}
		if got != tc.want {
			t.Fatalf("index %d: value %d", tc.index, got)
		}
	}
}

func TestEmptySequence(t *testing.T) {
	if _, ok := At([]int(nil), 0); ok {
		t.Fatal("empty sequence returned a present value")
	}
}
