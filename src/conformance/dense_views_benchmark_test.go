package conformance

import (
	"monkey-go/src/object"
	"testing"
)

// Compare equivalent broadcast construction and the first logical write.
// Use one immutable scalar and exclude source construction.
func BenchmarkRuntimeArrayStorageDenseBroadcast(b *testing.B) {
	value := &object.Integer{Value: 42}
	base, ok := object.NewTensor([]int{1, 1}, []object.Object{value})
	if !ok {
		b.Fatal("fixture")
	}
	shape := []int{64, 64}
	for _, tc := range []struct {
		name   string
		create func() (*object.Tensor, bool)
	}{
		{"filled", func() (*object.Tensor, bool) { return object.NewFilledTensor(shape, value, 4096) }},
		{"shared", func() (*object.Tensor, bool) { return base.BroadcastTo(shape, 4096) }},
	} {
		b.Run(tc.name+"/construct", func(b *testing.B) {
			b.ReportAllocs()
			var result *object.Tensor
			for b.Loop() {
				result, _ = tc.create()
			}
			verifyDenseBenchmark(b, result, 42)
		})
		b.Run(tc.name+"/construct_write", func(b *testing.B) {
			b.ReportAllocs()
			var result *object.Tensor
			for b.Loop() {
				view, _ := tc.create()
				result, _ = view.With(&object.Integer{Value: 7}, 63, 63)
			}
			verifyDenseBenchmark(b, result, 7)
		})
	}
}
func verifyDenseBenchmark(b *testing.B, t *object.Tensor, last int64) {
	b.Helper()
	if t == nil || t.Len() != 4096 {
		b.Fatal("wrong tensor length")
	}
	first, _ := t.At(0, 0)
	end, _ := t.At(63, 63)
	if first.(*object.Integer).Value != 42 || end.(*object.Integer).Value != last {
		b.Fatal("wrong tensor data")
	}
}
