package conformance

import (
	"monkey-go/src/object"
	"testing"
)

// Compare large shared ranges and small copied ranges without charging
// base construction. Report cumulative allocations, not retained RSS.
func BenchmarkRuntimeArrayStorageSlice(b *testing.B) {
	values := make([]object.Object, 4096)
	for i := range values { values[i] = &object.Integer{Value: int64(i)} }
	for _, mode := range arrayModes {
		base := object.NewArrayWithStorage(values, mode.mode)
		for range 3 { base, _ = base.With(0, values[0]) }
		for _, tc := range []struct{name string; lo, hi int64}{
			{"wide_3072", 512, 3584},
			{"tiny_16", 512, 528},
			{"full_4096", 0, 4096},
		} {
			b.Run(mode.name+"/"+tc.name, func(b *testing.B) {
				b.ReportAllocs()
				var result *object.Array
				for b.Loop() { result = base.Slice(tc.lo, tc.hi) }
				if result.Len() != int(tc.hi-tc.lo) { b.Fatal("incorrect slice length") }
				first, ok := result.At(0)
				if !ok || first.(*object.Integer).Value != tc.lo { b.Fatal("incorrect slice content") }
			})
		}
	}
}
