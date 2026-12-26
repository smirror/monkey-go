package sequence

import (
	"slices"
	"testing"
)

func TestMatmulGeometry(t *testing.T) {
	for _, tc := range []struct {
		a, b, out   []int
		index, x, y int
	}{
		{[]int{3}, []int{3}, []int{}, 0, 0, 0},
		{[]int{3}, []int{3, 2}, []int{2}, 1, 0, 1},
		{[]int{2, 3}, []int{3}, []int{2}, 1, 3, 0},
		{[]int{2, 3}, []int{3, 4}, []int{2, 4}, 6, 3, 2},
		{[]int{2, 3, 2, 3}, []int{2, 3, 3, 4}, []int{2, 3, 2, 4}, 46, 33, 62},
	} {
		p, ok := PlanMatmul(tc.a, tc.b)
		if !ok || !slices.Equal(p.Shape, tc.out) {
			t.Fatal(tc, p)
		}
		x, y := p.Bases(tc.index)
		if x != tc.x || y != tc.y {
			t.Fatal(tc, x, y)
		}
	}
}

func TestMatmulRejectsImplicitBatchOrScalar(t *testing.T) {
	for _, tc := range []struct{ a, b []int }{
		{nil, []int{1}},
		{[]int{1}, nil},
		{[]int{2, 1}, []int{2, 1}},
		{[]int{2, 2, 2}, []int{1, 2, 2}},
		{[]int{2, 2, 2}, []int{2, 2}},
	} {
		if _, ok := PlanMatmul(tc.a, tc.b); ok {
			t.Fatal(tc)
		}
	}
}
