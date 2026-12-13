package conformance

import (
	"io"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"testing"
)

// Numerical kernels are interpreted checked scalar operations, not BLAS.
// Lowering is excluded; measure the whole execution of each fixture.
func BenchmarkRuntimeArrayStorageDenseNumeric(b *testing.B){
	for _,tc:=range []struct{name,source,want string}{
		{"sum_64x64", "Tensor.zeros[i64]([64,64]).sum(0).shape()", "[64]"},
		{"matmul_16x16","Tensor.zeros[i64]([16,16]).matmul(Tensor.zeros[i64]([16,16])).isOk()","true"},
		{"explicit_broadcast_add_64x64","let z=Tensor.zeros[i64]([64,64]); let a=Tensor.zeros[i64]([64,1]).broadcastTo([64,64]).unwrapOr(z); let b=Tensor.zeros[i64]([1,64]).broadcastTo([64,64]).unwrapOr(z); a.add(b).isOk()","true"},
	}{
		b.Run(tc.name,func(b *testing.B){
			program:=lowerPerformance(b,checkPerformance(b,expandPerformance(b,parsePerformance(b,tc.source))))
			b.ReportAllocs()
			var result object.Object
			for b.Loop(){result=evaluator.Eval(program,evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out:io.Discard}))}
			if result==nil||result.Inspect()!=tc.want{b.Fatal("incorrect benchmark result",result)}
		})
	}
}
