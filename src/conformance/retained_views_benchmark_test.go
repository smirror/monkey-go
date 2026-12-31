package conformance

import (
	"monkey-go/src/object"
	"runtime"
	"testing"
)

const retentionElements = 32768
const retentionRoots = 8

// Each fixture builds an independent source and returns only its slice.
// The caller never retains a reference to the discarded source.
func retentionValues() []object.Object {
	values := make([]object.Object, retentionElements)
	for i := range values {
		values[i] = &object.Integer{Value: int64(i)}
	}
	return values
}
func retainedArray(mode object.ArrayStorageMode, n int) *object.Array {
	a := object.NewArrayWithStorage(retentionValues(), mode)
	if mode == object.AdaptiveArrays {
		for range 3 {
			a, _ = a.With(0, &object.Integer{})
		}
	}
	return a.Slice(0, int64(n))
}
func retainedTensor(n int) *object.Tensor {
	t, _ := object.NewTensor([]int{1, retentionElements}, retentionValues())
	view, _ := t.SliceAxis(1, 0, int64(n))
	return view
}

type retentionRoot interface {
	object.Object
	Len() int
}
type retentionFixture struct {
	name   string
	create func(int) retentionRoot
}

// Measure live heap, not allocation traffic. Force collection before and
// after retaining independent roots; report a signed delta per root. Noise
// from the Go runtime may dominate tiny/empty roots, so do not make an
// absolute byte-count assertion. No global fixture holds a base alive.
func liveHeapPerRoot[T any](create func() T, count int) float64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	roots := make([]T, count)
	for i := range roots {
		roots[i] = create()
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(roots)
	return float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)) / float64(count)
}

func BenchmarkRuntimeArrayStorageRetainedViews(b *testing.B) {
	var fixtures []retentionFixture
	for _, mode := range arrayModes {
		fixtures = append(fixtures, retentionFixture{mode.name, func(n int) retentionRoot { return retainedArray(mode.mode, n) }})
	}
	fixtures = append(fixtures, retentionFixture{"tensor", func(n int) retentionRoot { return retainedTensor(n) }})
	for _, mode := range arrayModes {
		fixtures = append(fixtures, retentionFixture{"tensor-from-" + mode.name, func(n int) retentionRoot {
			a := object.NewArrayWithStorage(retentionValues(), mode.mode)
			t, _ := a.ToTensor()
			view, _ := t.SliceAxis(0, 0, int64(n))
			return view
		}})
	}
	fixtures = append(fixtures, retentionFixture{"filled", func(n int) retentionRoot {
		t, _ := object.NewFilledTensor([]int{1, retentionElements}, &object.Integer{Value: 1}, retentionElements)
		view, _ := t.SliceAxis(1, 0, int64(n))
		return view
	}})
	for _, f := range fixtures {
		benchmarkRetentionFixture(b, f)
	}
}
func benchmarkRetentionFixture(b *testing.B, f retentionFixture) {
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"full", retentionElements}, {"wide", retentionElements * 3 / 4}, {"tiny", 16}, {"empty", 0},
	} {
		b.Run(f.name+"/"+tc.name, func(b *testing.B) {
			create := func() retentionRoot { return f.create(tc.n) }
			b.ReportAllocs()
			var root retentionRoot
			for b.Loop() {
				root = create()
			}
			if root.Len() != tc.n {
				b.Fatal("retention fixture length mismatch")
			}
			root = nil
			b.ReportMetric(liveHeapPerRoot(create, retentionRoots), "retained-B/root")
		})
	}
}
