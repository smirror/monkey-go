package conformance

import (
	"io"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"testing"
)

// Include checked numeric kernels and the cost of constructing their inputs.
// Lowering is excluded; measure the whole execution of each fixture.
func BenchmarkRuntimeArrayStorageDenseNumeric(b *testing.B) {
	for _, tc := range []struct{ name, source, want string }{
		{"sum_64x64", "Tensor.zeros<i64>([64,64]).sum(0).shape()", "[64]"},
		{"matmul_16x16", "Tensor.zeros<i64>([16,16]).matmul(Tensor.zeros<i64>([16,16])).isOk()", "true"},
		{"matmul_batch_4x8x8", "let z=Tensor.zeros<i64>([4,8,8]); z.matmul(z.transpose([0,2,1])).isOk()", "true"},
		{"matmul_vector_64", "let x=[1,2,3,4,5,6,7,8].broadcastTo([8,8]).unwrapOr(Tensor.zeros<i64>([8,8])).flatten(); x.matmul(x).unwrapOr(Tensor.zeros<i64>([])).get([]).unwrapOr(0)", "1632"},
		{"explicit_broadcast_add_64x64", "let z=Tensor.zeros<i64>([64,64]); let a=Tensor.zeros<i64>([64,1]).broadcastTo([64,64]).unwrapOr(z); let b=Tensor.zeros<i64>([1,64]).broadcastTo([64,64]).unwrapOr(z); a.add(b).isOk()", "true"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			program := lowerPerformance(b, checkPerformance(b, expandPerformance(b, parsePerformance(b, tc.source))))
			b.ReportAllocs()
			var result object.Object
			for b.Loop() {
				result = evaluator.Eval(program, evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out: io.Discard}))
			}
			if result == nil || result.Inspect() != tc.want {
				b.Fatal("incorrect benchmark result", result)
			}
		})
	}
}
