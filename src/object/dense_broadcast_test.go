package object

import (
	"math"
	"testing"
)

func TestDenseBroadcastSnapshot(t *testing.T) {
	base := denseTestTensor(t, []int{1, 3}, 1, 2, 3)
	view, ok := base.BroadcastTo([]int{2, 3}, 100)
	if !ok {
		t.Fatal("broadcast rejected")
	}
	assertDenseValues(t, view, []int{2, 3}, 1, 2, 3, 1, 2, 3)
	if &base.storage.data[0] != &view.storage.data[0] || view.storage.strides[0] != 0 {
		t.Fatal("broadcast did not share a zero-stride view")
	}
	changed, ok := view.With(&Integer{99}, 0, 1)
	if !ok {
		t.Fatal("broadcast update failed")
	}
	assertDenseValues(t, changed, []int{2, 3}, 1, 99, 3, 1, 2, 3)
	assertDenseValues(t, view, []int{2, 3}, 1, 2, 3, 1, 2, 3)
	assertDenseValues(t, base, []int{1, 3}, 1, 2, 3)
}

func TestDenseBroadcastShapeRules(t *testing.T) {
	base := denseTestTensor(t, []int{1, 3}, 1, 2, 3)
	for _, shape := range [][]int{{3}, {2, 4}, {-1, 3}, {100, 3}, {math.MaxInt, 3}} {
		if _, ok := base.BroadcastTo(shape, 100); ok {
			t.Fatal("invalid broadcast accepted", shape)
		}
	}
	empty, ok := base.BroadcastTo([]int{0, 3}, 100)
	if !ok {
		t.Fatal("singleton to zero")
	}
	assertDenseValues(t, empty, []int{0, 3})
	if _, ok := empty.BroadcastTo([]int{1, 3}, 100); ok {
		t.Fatal("zero expanded to one")
	}
	scalar := denseTestTensor(t, nil, 42)
	out, ok := scalar.BroadcastTo([]int{2, 2}, 100)
	if !ok {
		t.Fatal("scalar broadcast")
	}
	assertDenseValues(t, out, []int{2, 2}, 42, 42, 42, 42)
}

func TestDenseBroadcastReshapeAndSlice(t *testing.T) {
	base := denseTestTensor(t, []int{1, 2}, 10, 20)
	view, _ := base.BroadcastTo([]int{3, 2}, 100)
	transposed, _ := view.Transpose([]int64{1, 0})
	flat, ok := transposed.Reshape([]int{6})
	if !ok {
		t.Fatal("reshape of broadcast permutation")
	}
	assertDenseValues(t, flat, []int{6}, 10, 10, 10, 20, 20, 20)
	section, _ := transposed.SliceAxis(1, 1, 3)
	assertDenseValues(t, section, []int{2, 2}, 10, 10, 20, 20)
	for _, i := range []int{-1, section.Len()} {
		if _, ok := section.FlatAt(i); ok {
			t.Fatal("invalid flat index")
		}
	}
}
