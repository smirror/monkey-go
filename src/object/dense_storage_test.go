package object

import (
	"math"
	"slices"
	"testing"
)

func TestDenseViewsAndShape(t *testing.T) {
	a, _ := NewMatrix(2, 3, []Object{&Integer{1}, &Integer{2}, &Integer{3}, &Integer{4}, &Integer{5}, &Integer{6}})
	b := a.Transpose()
	if b.Inspect() != "[1, 4; 2, 5; 3, 6]" {
		t.Fatal(b.Inspect())
	}
	c, ok := b.With(-1, -1, &Integer{9})
	if !ok || c.Inspect() != "[1, 4; 2, 5; 3, 9]" || a.Inspect() != "[1, 2, 3; 4, 5, 6]" {
		t.Fatal("view update")
	}
	flat, ok := b.ToTensor().Reshape([]int{6})
	if !ok || flat.Inspect() != "Tensor(shape=[6], values=[1, 4, 2, 5, 3, 6])" {
		t.Fatal(flat)
	}
	if _, ok = flat.Reshape([]int{7}); ok {
		t.Fatal("invalid reshape")
	}
}
func TestDenseEmptyScalarAndOverflow(t *testing.T) {
	a, _ := NewMatrix(0, 3, nil)
	b, _ := NewMatrix(3, 0, nil)
	if a == nil || b == nil {
		t.Fatal("empty matrix rejected")
	}
	if equal, err := EqualValues(a, b); equal || err != nil {
		t.Fatal("distinct empty shapes")
	}
	if equal, err := EqualValues(a.Transpose(), b); !equal || err != nil {
		t.Fatal("empty transpose")
	}
}

func TestDenseRankZero(t *testing.T) {
	scalar, ok := NewTensor(nil, []Object{&Integer{42}})
	if !ok {
		t.Fatal("rank-zero")
	}
	v, ok := scalar.At()
	if !ok || v.Inspect() != "42" {
		t.Fatal("scalar lookup")
	}
	if _, ok = scalar.At(0); ok {
		t.Fatal("rank mismatch")
	}
}

func TestDenseShapeOverflow(t *testing.T) {
	if _, ok := NewTensor([]int{math.MaxInt, 2}, nil); ok {
		t.Fatal("overflow")
	}
	if _, ok := NewTensor([]int{0, -1}, nil); ok {
		t.Fatal("negative dimension")
	}
	empty, ok := NewTensor([]int{math.MaxInt, 0, math.MaxInt}, nil)
	if !ok {
		t.Fatal("empty product overflow")
	}
	view, ok := empty.Reshape([]int{0, 3})
	if !ok || !slices.Equal(view.Shape(), []int{0, 3}) {
		t.Fatal("empty reshape")
	}
}

func TestFilledTensorViewsAndFirstWrite(t *testing.T) {
	shape := []int{2, 3}
	base, ok := NewFilledTensor(shape, &Integer{42}, 6)
	if !ok {
		t.Fatal("fill failed")
	}
	shape[0] = 0
	flat, ok := base.Reshape([]int{6})
	if !ok || flat.storage.backingLen() != 1 {
		t.Fatal("reshape did not preserve the repeated scalar")
	}
	view, ok := base.SliceAxis(1, 1, 3)
	if !ok {
		t.Fatal("slice failed")
	}
	changed, ok := view.With(&Integer{7}, -1, -1)
	if !ok || changed.Inspect() != "Tensor(shape=[2 2], values=[42, 42, 42, 7])" {
		t.Fatal("unexpected write", changed)
	}
	for _, original := range []*Tensor{base, flat, view} {
		if _, ok := original.FlatAt(original.Len()); ok {
			t.Fatal("accepted an index past the logical end")
		}
		for i := range original.Len() {
			if v, ok := original.FlatAt(i); !ok || v.Inspect() != "42" {
				t.Fatal("mutated source", i)
			}
		}
	}
	if _, ok := NewFilledTensor([]int{2, 3}, &Integer{1}, 5); ok {
		t.Fatal("ignored limit")
	}
}
