package conformance

import (
	"io"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"testing"
)

// Both pipelines start with the same materialized array and use the same
// callbacks and result. Lowering is outside the timed region. Report
// allocation traffic, not live retained heap.
func BenchmarkRuntimeArrayStorageIterator(b *testing.B){
	array:="["+integerList(1024)+"]"
	for _,tc:=range []struct{name,expr,want string}{
		{"full_eager",".map(fn(x){x*2}).filter(fn(x){x%4==0}).len()","512"},
		{"full_lazy",".iter().map(fn(x){x*2}).filter(fn(x){x%4==0}).collect().len()","512"},
		{"first_eager",".map(fn(x){x*2}).filter(fn(x){x%4==0})[:8].len()","8"},
		{"first_lazy",".iter().map(fn(x){x*2}).filter(fn(x){x%4==0}).take(8).collect().len()","8"},
	}{
		b.Run(tc.name,func(b *testing.B){
			program:=lowerPerformance(b,checkPerformance(b,expandPerformance(b,parsePerformance(b,array+tc.expr))))
			b.ReportAllocs()
			var result object.Object
			for b.Loop(){
				env:=evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out:io.Discard})
				result=evaluator.Eval(program,env)
			}
			requirePerformanceValue(b,result,"INTEGER",tc.want)
		})
	}
}
