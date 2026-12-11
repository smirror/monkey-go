package object

import "testing"

func TestArraySliceValueAndRetention(t *testing.T) {
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays, AdaptiveArrays} {
		values := make([]Object, 256)
		for i := range values {
			values[i] = &Integer{Value: int64(i)}
		}
		base := NewArrayWithStorage(values, mode)
		// Exercise the promoted adaptive case as well.
		for range 3 {
			base, _ = base.With(0, &Integer{Value: 0})
		}
		wide := base.Slice(32, 224)
		assertSliceValue(t, wide, 192, 32, 223)
		small := wide.Slice(1, 2)
		assertSliceValue(t, small, 1, 33, 33)
		if _, shared := small.storage.(*arraySliceStorage); shared {
			t.Fatal("small nested slice retained its large base")
		}
		if base.storage != nil {
			view, shared := wide.storage.(*arraySliceStorage)
			if !shared || view.base != base.storage {
				t.Fatal("wide immutable range did not share storage")
			}
			nested := wide.Slice(0, 128)
			next, ok := nested.storage.(*arraySliceStorage)
			if !ok || next.base != base.storage || next.offset != 32 {
				t.Fatal("nested view did not flatten")
			}
		}
		updated, ok := wide.With(-1, &Integer{Value: 42})
		if !ok { t.Fatal("slice update failed") }
		assertSliceValue(t, updated, 192, 32, 42)
		assertSliceValue(t, wide, 192, 32, 223)
		assertSliceValue(t, base, 256, 0, 255)
		assertSliceValue(t, wide.Push(&Integer{Value: 99}), 193, 32, 99)
		assertSliceValue(t, base.Slice(128, 256).Push(&Integer{Value: 99}), 129, 128, 99)
		boxes := wide.CopyElements()
		boxes[0] = &Integer{Value: -1}
		assertSliceValue(t, wide, 192, 32, 223)
	}
}

func assertSliceValue(t *testing.T, value *Array, length int, first, last int64) {
	t.Helper()
	if value.Len() != length { t.Fatal("incorrect slice length") }
	a, ok := value.At(0)
	b, present := value.At(-1)
	if !ok || !present || a.(*Integer).Value != first || b.(*Integer).Value != last {
		t.Fatal("incorrect slice elements")
	}
	if _, ok := value.At(int64(length)); ok { t.Fatal("slice exposed a base element outside its range") }
}

func TestBoxedSliceHostSlotsIndependent(t *testing.T) {
	base := &Array{Elements: []Object{&Integer{Value: 1}, &Integer{Value: 2}}}
	view := base.Slice(0, 2)
	view.Elements[0] = &Integer{Value: 3}
	assertSliceValue(t, base, 2, 1, 2)
}
