package object

import (
	"slices"
	"testing"
)

func TestAxisReductionLogicalLaneOrder(t *testing.T) {
	base := denseTestTensor(t, []int{2, 3}, 1, 2, 3, 4, 5, 6)
	view, _ := base.Transpose([]int64{1, 0})
	for _, tc := range []struct {
		axis  int64
		shape []int
		lanes [][]int64
	}{
		{0, []int{2}, [][]int64{{1, 2, 3}, {4, 5, 6}}},
		{-1, []int{3}, [][]int64{{1, 4}, {2, 5}, {3, 6}}},
	} {
		r, ok := view.Reduction(tc.axis, 10)
		if !ok || !slices.Equal(r.Shape(), tc.shape) {
			t.Fatal("invalid reduction shape")
		}
		for i, lane := range tc.lanes {
			for j, want := range lane {
				got, ok := r.At(i, j)
				if !ok || got.(*Integer).Value != want {
					t.Fatal("invalid lane", i, j, got)
				}
			}
		}
	}
}

func TestAxisReductionEmptyAndBounds(t *testing.T) {
	base := denseTestTensor(t, []int{2, 0, 3})
	r, ok := base.Reduction(1, 6)
	if !ok {
		t.Fatal("empty axis rejected")
	}
	if r.Len() != 6 || r.Width() != 0 {
		t.Fatal("empty axis shape")
	}
	if _, ok := r.At(0, 0); ok {
		t.Fatal("empty axis returned element")
	}
	if _, ok := base.Reduction(1, 5); ok {
		t.Fatal("output cap ignored")
	}
	if _, ok := base.Reduction(3, 6); ok {
		t.Fatal("invalid axis")
	}
}

func TestAxisReductionScalarAndIndices(t *testing.T) {
	one := denseTestTensor(t, []int{1}, 42)
	r, ok := one.Reduction(0, 1)
	if !ok || len(r.Shape()) != 0 {
		t.Fatal("rank zero result")
	}
	for _, p := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if _, ok := r.At(p[0], p[1]); ok {
			t.Fatal("invalid lane position")
		}
	}
}

func TestAxisReductionBroadcastLanes(t *testing.T) {
	base := denseTestTensor(t, []int{1, 2}, 10, 20)
	view, _ := base.BroadcastTo([]int{3, 2}, 10)
	r, ok := view.Reduction(0, 10)
	if !ok {
		t.Fatal("broadcast lanes rejected")
	}
	for i, want := range []int64{10, 20} {
		for j := range 3 {
			got, _ := r.At(i, j)
			if got.(*Integer).Value != want {
				t.Fatal("zero stride lost")
			}
		}
	}
}

func TestCommonBroadcastShape(t *testing.T) {
	for _, tc := range []struct {
		a, b, want []int
		ok         bool
	}{
		{[]int{2, 1, 3}, []int{4, 3}, []int{2, 4, 3}, true},
		{nil, []int{2, 3}, []int{2, 3}, true},
		{[]int{0, 3}, []int{1, 3}, []int{0, 3}, true},
		{[]int{1, 3}, []int{0, 3}, []int{0, 3}, true},
		{[]int{0}, []int{2}, nil, false},
		{[]int{2, 3}, []int{2, 4}, nil, false},
		{[]int{-1}, nil, nil, false},
	} {
		shape, ok := CommonBroadcastShape(tc.a, tc.b)
		if ok != tc.ok || !slices.Equal(shape, tc.want) {
			t.Fatalf("%v %v: %v %v", tc.a, tc.b, shape, ok)
		}
	}
}
