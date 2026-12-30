package object

import "testing"

func sliceTestBase(mode ArrayStorageMode) *Array {
	values := make([]Object, 256)
	for i := range values {
		values[i] = &Integer{Value: int64(i)}
	}
	base := NewArrayWithStorage(values, mode)
	// Exercise the promoted adaptive case as well.
	for range 3 {
		base, _ = base.With(0, &Integer{Value: 0})
	}
	return base
}

func TestArraySliceValueAndRetention(t *testing.T) {
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays, AdaptiveArrays} {
		base := sliceTestBase(mode)
		wide := base.Slice(32, 224)
		assertSliceValue(t, wide, sliceExpectation{192, 32, 223})
		assertSmallSliceCopied(t, wide)
		if base.storage != nil {
			assertSharedSlice(t, base, wide)
		}
		assertSliceUpdates(t, base, wide)
	}
}

func assertSmallSliceCopied(t *testing.T, wide *Array) {
	t.Helper()
	small := wide.Slice(1, 2)
	assertSliceValue(t, small, sliceExpectation{1, 33, 33})
	if _, shared := small.storage.(*arraySliceStorage); shared {
		t.Fatal("small nested slice retained its large base")
	}
	empty := wide.Slice(1, 1)
	if empty.Len() != 0 {
		t.Fatal("expected empty slice")
	}
	if _, shared := empty.storage.(*arraySliceStorage); shared {
		t.Fatal("empty slice retained its base")
	}
}

func assertSharedSlice(t *testing.T, base, wide *Array) {
	t.Helper()
	view, shared := wide.storage.(*arraySliceStorage)
	if !shared || view.base != base.storage {
		t.Fatal("wide immutable range did not share storage")
	}
	nested := wide.Slice(0, 128)
	next, ok := nested.storage.(*arraySliceStorage)
	if !ok {
		t.Fatal("expected shared nested slice")
	}
	if next.base != base.storage || next.offset != 32 {
		t.Fatal("nested view did not flatten")
	}
}

func assertSliceUpdates(t *testing.T, base, wide *Array) {
	t.Helper()
	updated, ok := wide.With(-1, &Integer{Value: 42})
	if !ok {
		t.Fatal("slice update failed")
	}
	assertSliceValue(t, updated, sliceExpectation{192, 32, 42})
	assertSliceValue(t, wide, sliceExpectation{192, 32, 223})
	assertSliceValue(t, base, sliceExpectation{256, 0, 255})
	assertSliceValue(t, wide.Push(&Integer{Value: 99}), sliceExpectation{193, 32, 99})
	assertSliceValue(t, base.Slice(128, 256).Push(&Integer{Value: 99}), sliceExpectation{129, 128, 99})
	boxes := wide.CopyElements()
	boxes[0] = &Integer{Value: -1}
	assertSliceValue(t, wide, sliceExpectation{192, 32, 223})
}

type sliceExpectation struct {
	length      int
	first, last int64
}

func assertSliceValue(t *testing.T, value *Array, want sliceExpectation) {
	t.Helper()
	if value.Len() != want.length {
		t.Fatal("incorrect slice length")
	}
	assertSliceInteger(t, value, 0, want.first)
	assertSliceInteger(t, value, -1, want.last)
	if _, ok := value.At(int64(want.length)); ok {
		t.Fatal("slice exposed a base element outside its range")
	}
}

func assertSliceInteger(t *testing.T, value *Array, index, want int64) {
	t.Helper()
	got, ok := value.At(index)
	if !ok || got.(*Integer).Value != want {
		t.Fatalf("index %d: incorrect slice element", index)
	}
}

func TestBoxedSliceHostSlotsIndependent(t *testing.T) {
	base := &Array{Elements: []Object{&Integer{Value: 1}, &Integer{Value: 2}}}
	view := base.Slice(0, 2)
	view.Elements[0] = &Integer{Value: 3}
	assertSliceValue(t, base, sliceExpectation{2, 1, 2})
	empty := base.Slice(0, 0)
	if empty.Elements != nil {
		t.Fatal("empty boxed slice retains backing allocation")
	}
}

func TestPackedSliceTypeChangingUpdates(t *testing.T) {
	base := sliceTestBase(PackedArrays)
	view := base.Slice(0, 192)
	changed, ok := view.With(0, &String{Value: "text"})
	if !ok {
		t.Fatal("packed slice update rejected")
	}
	first, _ := changed.At(0)
	if first.Inspect() != "text" {
		t.Fatal("packed slice fallback changed value")
	}
	assertSliceValue(t, view, sliceExpectation{192, 0, 191})
	assertSliceValue(t, base, sliceExpectation{256, 0, 255})
	grown := base.Slice(128, 256).Push(&String{Value: "tail"})
	last, _ := grown.At(-1)
	if last.Inspect() != "tail" || grown.Len() != 129 {
		t.Fatal("packed suffix fallback lost appended value")
	}
}

func TestSliceStorageRejectsDirectOutOfRangeAccess(t *testing.T) {
	base := sliceTestBase(PackedArrays)
	view := base.Slice(0, 192)
	if _, ok := view.storage.With(192, &Integer{Value: 1}); ok {
		t.Fatal("slice storage accepted an out-of-range update")
	}
}
