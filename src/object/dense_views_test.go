package object

import (
	"math"
	"slices"
	"testing"
)

func denseTestTensor(t *testing.T, shape []int, values ...int64) *Tensor {
	t.Helper()
	data := make([]Object, len(values))
	for i, v := range values {
		data[i] = &Integer{Value: v}
	}
	out, ok := NewTensor(shape, data)
	if !ok {
		t.Fatal("invalid test shape")
	}
	return out
}

func assertDenseValues(t *testing.T, v *Tensor, shape []int, values ...int64) {
	t.Helper()
	if !slices.Equal(v.Shape(), shape) || v.Len() != len(values) {
		t.Fatal("wrong shape or length", v.Shape(), v.Len())
	}
	for i, want := range values {
		got, ok := v.FlatAt(i)
		if !ok || got.(*Integer).Value != want {
			t.Fatalf("logical element %d: got %v want %d", i, got, want)
		}
	}
}

func TestDensePermutation(t *testing.T) {
	base := denseTestTensor(t, []int{2, 2, 3}, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)
	view, ok := base.Transpose([]int64{-1, 0, 1})
	if !ok {
		t.Fatal("valid permutation rejected")
	}
	assertDenseValues(t, view, []int{3, 2, 2}, 0, 3, 6, 9, 1, 4, 7, 10, 2, 5, 8, 11)
	if &view.storage.data[0] != &base.storage.data[0] {
		t.Fatal("permutation copied storage")
	}
	for _, axes := range [][]int64{{0, 1}, {0, 0, 2}, {0, 1, 3}, {0, 1, math.MinInt64}} {
		if _, ok := base.Transpose(axes); ok {
			t.Fatal("invalid permutation accepted", axes)
		}
	}
}

func TestMatrixWindowStridesAndRetention(t *testing.T) {
	base := denseTestTensor(t, []int{2, 4}, 0, 1, 2, 3, 4, 5, 6, 7)
	m := (&Matrix{base.storage}).Transpose()
	wide := m.Window(-3, math.MaxInt64, math.MinInt64, 2)
	assertDenseValues(t, wide.ToTensor(), []int{3, 2}, 1, 5, 2, 6, 3, 7)
	if &wide.storage.data[0] != &base.storage.data[0] {
		t.Fatal("large window not shared")
	}
	tiny := wide.Window(1, 3, -1, 2)
	assertDenseValues(t, tiny.ToTensor(), []int{2, 1}, 6, 7)
	if len(tiny.storage.data) != 2 {
		t.Fatal("small window retained base")
	}
	empty := wide.Window(3, 1, 0, 1)
	assertDenseValues(t, empty.ToTensor(), []int{0, 1})
	if len(empty.storage.data) != 0 {
		t.Fatal("empty window retained base")
	}
}

func TestDenseSliceSharingAndCompaction(t *testing.T) {
	base := denseTestTensor(t, []int{2, 4}, 0, 1, 2, 3, 4, 5, 6, 7)
	wide, ok := base.SliceAxis(-1, 1, 4)
	if !ok {
		t.Fatal("slice rejected")
	}
	assertDenseValues(t, wide, []int{2, 3}, 1, 2, 3, 5, 6, 7)
	if &wide.storage.data[0] != &base.storage.data[0] {
		t.Fatal("large slice not shared")
	}
	tiny, ok := wide.SliceAxis(1, -1, math.MaxInt64)
	if !ok {
		t.Fatal("nested slice rejected")
	}
	assertDenseValues(t, tiny, []int{2, 1}, 3, 7)
	if len(tiny.storage.data) != 2 {
		t.Fatal("small slice retained base")
	}
	empty, _ := wide.SliceAxis(1, 2, 1)
	assertDenseValues(t, empty, []int{2, 0})
	if len(empty.storage.data) != 0 {
		t.Fatal("empty slice retained base")
	}
	if _, ok := wide.SliceAxis(2, 0, 1); ok {
		t.Fatal("invalid axis accepted")
	}
}
