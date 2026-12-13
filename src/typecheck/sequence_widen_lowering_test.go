package typecheck_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestSequenceWidenCheckedLowering(t *testing.T){
	for _,source:=range []string{
		"let d:Tensor[i64]=[42]; d",
		"let d:Tensor[f64]=[1,2;3,4]; d",
		"let x=some([42]); let d:Option[Tensor[i64]]=x; d",
		"let x:Result[Matrix[i64],String]=ok([42;]); let d:Result[Tensor[i64],String]=x; d",
		"let x=if true {[42]}else{[42;]}; let d:Tensor[i64]=x; d",
		"fn f[T](x:Option[Tensor[T]]){x}; let a=some([42]); f(a)",
		"let a=[42]; let x:Tensor[i64] | String=a; x",
		"let a=some([42]); let x:Option[Tensor[i64]] | String=a; x",
		"fn f(x:Tensor[i64] | String){x}; f([42])",
		"let a=[42]; let x:Array[i64] | Tensor[i64]=a; x",
	}{
		r:=engine.NewSession(engine.Options{Typed:true}).Execute("widen.mk",source)
		if len(r.Diagnostics)!=0{t.Fatal(r.Diagnostics)}
	}
}
