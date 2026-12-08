package conformance

import (
	"io"
	"monkey-go/src/engine"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"testing"
)

var arrayModes=[]struct{name string;mode object.ArrayStorageMode}{
	{"boxed",object.BoxedArrays},{"chunked",object.ChunkedArrays},{"packed",object.PackedArrays},
}

func TestExperimentalArrayWorkloadParity(t *testing.T){
	for _,mode:=range arrayModes{
		t.Run(mode.name,func(t *testing.T){
			for _,w:=range performanceWorkloads(){
				t.Run(w.name,func(t *testing.T){
					session:=engine.NewSession(engine.Options{Typed:true,Stdout:io.Discard,ExperimentalArrayStorage:mode.mode})
					requirePerformanceResult(t,session.Execute("bench.mk",w.source),w.kind,w.want)
				})
			}
			for _,tc:=range []struct{source,kind,want string}{
				{`let mut a=[1,2]; let b=a; a[0]=3; (a,b)`,"TUPLE","([3, 2], [1, 2])"},
				{`let a=[3,1,2]; a.sort().reverse().rest().map(fn(x){x*2}).filter(fn(x){x>2})`,"ARRAY","[4]"},
				{`let c=ref(1); let a=[c]; let b=a.push(c); c.write(42); b.get(-1).unwrapOr(c).read()`,"INTEGER","42"},
				{`let a=[1,"x"]; a.get(-1).unwrapOr("none")`,"STRING","x"},
				{`let a=[[1,2],[3,4]]; match a.toMatrix(){Result.Ok(m)=>m.shape(), Result.Err(_)=>(0,0)}`,"TUPLE","(2, 2)"},
			}{
				session:=engine.NewSession(engine.Options{Typed:true,Stdout:io.Discard,ExperimentalArrayStorage:mode.mode})
				requirePerformanceResult(t,session.Execute("array.mk",tc.source),tc.kind,tc.want)
			}
		})
	}
}

func BenchmarkRuntimeArrayStorage(b *testing.B){
	for _,w:=range performanceWorkloads(){
		b.Run(w.name,func(b *testing.B){
			program:=lowerPerformance(b,checkPerformance(b,expandPerformance(b,parsePerformance(b,w.source))))
			for _,mode:=range arrayModes{
				b.Run(mode.name+"/interp_execute",func(b *testing.B){
					b.ReportAllocs()
					var result object.Object
					for b.Loop(){
						env:=evaluator.NewRuntimeEnvironmentWithOptions(evaluator.RuntimeOptions{Out:io.Discard,ExperimentalArrayStorage:mode.mode})
						result=evaluator.Eval(program,env)
					}
					requirePerformanceValue(b,result,w.kind,w.want)
				})
				b.Run(mode.name+"/fresh_typed",func(b *testing.B){
					b.ReportAllocs()
					var result engine.Result
					for b.Loop(){
						s:=engine.NewSession(engine.Options{Typed:true,Stdout:io.Discard,ExperimentalArrayStorage:mode.mode})
						result=s.Execute("bench.mk",w.source)
					}
					requirePerformanceResult(b,result,w.kind,w.want)
				})
			}
		})
	}
}
