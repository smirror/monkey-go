package object

import "testing"

func TestArrayTensorBackingSharing(t *testing.T) {
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays, AdaptiveArrays} {
		t.Run(modeName(mode), func(t *testing.T) {
			a := NewArrayWithStorage([]Object{&Integer{1}, &Integer{2}, &Integer{3}, &Integer{4}}, mode)
			tensor, ok := a.ToTensor()
			if !ok {
				t.Fatal("widen failed")
			}
			assertDenseValues(t, tensor, []int{4}, 1, 2, 3, 4)
			if a.storage != nil && tensor.storage.backing != a.storage {
				t.Fatal("immutable backing not shared")
			}
			checkArrayTensorSnapshot(t, a, tensor)
		})
	}
}

func modeName(mode ArrayStorageMode) string {
	return []string{"boxed", "chunked", "packed", "adaptive"}[mode]
}

func checkArrayTensorSnapshot(t *testing.T, a *Array, tensor *Tensor) {
	t.Helper()
	matrix, _ := tensor.Reshape([]int{2, 2})
	view, _ := matrix.Transpose([]int64{1, 0})
	assertDenseValues(t, view, []int{2, 2}, 1, 3, 2, 4)
	lanes, ok := view.Reduction(1, 4)
	if !ok {
		t.Fatal("reduction failed")
	}
	if got, valid := lanes.At(0, 1); !valid || got.Inspect() != "3" {
		t.Fatal("wrong transposed lane")
	}
	changed, _ := matrix.With(&Integer{99}, 0, 1)
	assertDenseValues(t, changed, []int{2, 2}, 1, 99, 3, 4)
	assertDenseValues(t, matrix, []int{2, 2}, 1, 2, 3, 4)
	b, _ := tensor.AsArray()
	b, _ = b.With(1, &Integer{7})
	if a.Inspect() != "[1, 2, 3, 4]" || b.Inspect() != "[1, 7, 3, 4]" {
		t.Fatal("array alias changed")
	}
}

func TestArrayTensorSmallViewDoesNotRetainBacking(t *testing.T) {
	values := make([]Object, 1024)
	for i := range values {
		values[i] = &Integer{int64(i)}
	}
	a := NewArrayWithStorage(values, PackedArrays)
	tensor, _ := a.ToTensor()
	wide, _ := tensor.SliceAxis(0, 0, 768)
	tiny, _ := wide.SliceAxis(0, 7, 8)
	if wide.storage.backing == nil {
		t.Fatal("wide view copied")
	}
	if tiny.storage.backingLen() != 1 {
		t.Fatal("tiny view retains original backing")
	}
	assertDenseValues(t, tiny, []int{1}, 7)
	empty, _ := tensor.SliceAxis(0, 0, 0)
	if empty.storage.backingLen() != 0 {
		t.Fatal("empty view retains original backing")
	}
}

func TestArrayTensorBroadcastUpdatesDoNotAlias(t *testing.T) {
	a := NewArrayWithStorage([]Object{&Integer{42}}, PackedArrays)
	tensor, _ := a.ToTensor()
	view, _ := tensor.BroadcastTo([]int{4}, 100)
	updated, _ := view.With(&Integer{7}, 2)
	assertDenseValues(t, view, []int{4}, 42, 42, 42, 42)
	assertDenseValues(t, updated, []int{4}, 42, 42, 7, 42)
	assertDenseValues(t, tensor, []int{1}, 42)
}

func TestBoxedHostSlotsAreNotShared(t *testing.T) {
	a := &Array{Elements: []Object{&Integer{1}}}
	tensor, _ := a.ToTensor()
	a.Elements[0] = &Integer{9}
	assertDenseValues(t, tensor, []int{1}, 1)
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays} {
		invalid := NewArrayWithStorage([]Object{&Null{}}, mode)
		if _, ok := invalid.ToTensor(); ok {
			t.Fatal("legacy null accepted")
		}
	}
}

func TestReductionReadsArrayBacking(t *testing.T) {
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays, AdaptiveArrays} {
		t.Run(modeName(mode), func(t *testing.T) {
			array := NewArrayWithStorage([]Object{&Integer{1}, &Integer{2}}, mode)
			tensor, ok := array.ToTensor()
			if !ok {
				t.Fatal("conversion failed")
			}
			lanes, ok := tensor.Reduction(0, 2)
			if !ok {
				t.Fatal("reduction failed")
			}
			if value, ok := lanes.At(0, 1); !ok || value.Inspect() != "2" {
				t.Fatal(value)
			}
		})
	}
}

func TestChunkedTensorValidatesOnlySelectedRange(t *testing.T) {
	values := make([]Object, 128)
	for i := range values {
		values[i] = &Integer{int64(i)}
	}
	values[0], values[127] = nil, &Null{}
	a := NewArrayWithStorage(values, ChunkedArrays)
	for _, invalid := range []*Array{a, a.Slice(1, 128)} {
		if _, ok := invalid.ToTensor(); ok {
			t.Fatal("invalid element was accepted")
		}
	}
	valid, ok := a.Slice(1, 127).ToTensor()
	if !ok || valid.Len() != 126 {
		t.Fatal("valid inner slice was rejected")
	}
	if v, ok := valid.At(0); !ok || v.(*Integer).Value != 1 {
		t.Fatal("lost slice offset", v)
	}
}
