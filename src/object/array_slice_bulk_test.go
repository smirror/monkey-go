package object

import (
	"math"
	"monkey-go/src/types"
	"testing"
)

func TestPackedSliceBulkMaterialization(t *testing.T) {
	for _, fixture := range bulkFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			values := make([]Object, 256)
			for i := range values {
				values[i] = fixture.value(i)
			}
			base := NewArrayWithStorage(values, PackedArrays)
			view := base.Slice(3, 195)
			first, second := view.CopyElements(), view.CopyElements()
			if len(first) != 192 || len(second) != 192 {
				t.Fatal("wrong slice materialization length")
			}
			for i, value := range first {
				if value == second[i] || (i > 0 && value == first[i-1]) {
					t.Fatal("packed boxes are not independent")
				}
				want := values[i+3]
				equal, err := EqualValues(value, want)
				if err != nil || !equal || !types.Equal(NumberDescriptor(value), NumberDescriptor(want)) {
					t.Fatalf("value or width mismatch at %d", i)
				}
				switch v := want.(type) {
				case *Float32:
					if math.Float32bits(value.(*Float32).Value) != math.Float32bits(v.Value) {
						t.Fatal("binary32 bits changed")
					}
				case *Float:
					if math.Float64bits(value.(*Float).Value) != math.Float64bits(v.Value) {
						t.Fatal("binary64 bits changed")
					}
				}
			}
			first[0] = &Integer{Value: -1}
			v, _ := view.At(0)
			equal, err := EqualValues(v, second[0])
			if err != nil || !equal {
				t.Fatal("host slot replacement changed source")
			}
		})
	}
}

func TestExperimentalTailSharesBoundedRange(t *testing.T) {
	for _, mode := range []ArrayStorageMode{ChunkedArrays, PackedArrays, AdaptiveArrays} {
		base := sliceTestBase(mode)
		tail := base.Tail()
		assertSliceValue(t, tail, sliceExpectation{255, 1, 255})
		if view, ok := tail.storage.(*arraySliceStorage); !ok || view.base != base.storage {
			t.Fatal("large tail did not share immutable storage")
		}
		for range 200 {
			tail = tail.Tail()
		}
		assertSliceValue(t, tail, sliceExpectation{55, 201, 255})
		if view, ok := tail.storage.(*arraySliceStorage); ok && view.length < view.base.Len()-view.base.Len()/2 {
			t.Fatal("tail retained an oversized base")
		}
		assertSliceValue(t, base, sliceExpectation{256, 0, 255})
	}
}

func BenchmarkArrayHostCopyComparisonSlice(b *testing.B) {
	base := sliceTestBase(PackedArrays)
	view := base.Slice(3, 195)
	b.Run("per_index", func(b *testing.B) {
		b.ReportAllocs()
		var out []Object
		for b.Loop() {
			out = make([]Object, view.Len())
			for i := range out {
				out[i], _ = view.At(int64(i))
			}
		}
		if len(out) != view.Len() {
			b.Fatal("wrong length")
		}
	})
	b.Run("bulk", func(b *testing.B) {
		b.ReportAllocs()
		var out []Object
		for b.Loop() {
			out = view.CopyElements()
		}
		if len(out) != view.Len() {
			b.Fatal("wrong length")
		}
	})
}
