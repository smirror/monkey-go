package conformance

import (
	"monkey-go/src/object"
	"strconv"
	"testing"
)

// Compare the same logical conversion, reshape, read and update with
// boxed, chunked, packed and adaptive source snapshots. Construction is
// outside timed regions; no benchmark changes the original array.
func BenchmarkRuntimeArrayStorageTensorBridge(b *testing.B) {
	for _, size := range []int{16, 4096} {
		values := make([]object.Object, size)
		for i := range values {
			values[i] = &object.Integer{Value: int64(i)}
		}
		for _, mode := range arrayModes {
			a := object.NewArrayWithStorage(values, mode.mode)
			if mode.mode == object.AdaptiveArrays {
				for range 3 {
					a, _ = a.With(0, &object.Integer{})
				}
			}
			benchmarkTensorBridge(b, a, mode.name)
		}
	}
}

func benchmarkTensorBridge(b *testing.B, a *object.Array, name string) {
	b.Run(name+"/"+strconv.Itoa(a.Len()), func(b *testing.B) {
		b.ReportAllocs()
		var out *object.Tensor
		for b.Loop() {
			t, _ := a.ToTensor()
			out, _ = t.Reshape([]int{4, a.Len() / 4})
		}
		v, _ := out.FlatAt(out.Len() - 1)
		if v.(*object.Integer).Value != int64(a.Len()-1) {
			b.Fatal("conversion mismatch")
		}
	})
}
