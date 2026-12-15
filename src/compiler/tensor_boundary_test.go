package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestTensorVMParity(t *testing.T) {
	for _, source := range []string{
		"let a:Tensor[i64,1]=[1,2]; a",
		"let a:Tensor[i64,1]=[1,2]; a[-1]",
		"fn f(a:Tensor[i64,1])->Tensor[i64,1]{a}; f([42])",
		"alias Values[T]=Tensor[T,1]; let a:Values[u8]=[42]; a",
		"let a:Tensor[i64,1]=[1]; for x in a {x}; a",
		"let t:Tensor[i64]=[42]; t",
		"let t:Tensor[i64]=[42]; 0",
		"fn f(x:Tensor[i64])->i64{42}; f([1])",
		"fn f()->Tensor[i64]{[42]}; f()",
		"let a:Array[Tensor[i64]]=[[42]]; a",
		"let x=some([42]); let t:Option[Tensor[i64]]=x; t",
		"Tensor.zeros[i64]([1,1,1])",
		"Tensor.zeros[i64]([])",
		"let t:Tensor[i64]=[42];Tensor.narrow[Array[i64]](t)",
		"Tensor.zeros[i64]([2,3,4]).map(fn(x){x+1}).sum(0)",
		"[1,2;3,4].transpose().get(0,1)",
		"let t:Tensor[i64]=[1,2;3,4];t.reshape([4])",
		"let mut a=[1,2;3,4]; a[-1,0]+=5; a[1,0]",
		"let mut a=[Tensor.zeros[i64]([2,3,2])]; a[0,1,0,1]=42; a[0,1,0,1]",
		"let a=[[1,2],[3,4]];a[3,1/0]",
	} {
		t.Run(source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("rank.mk", source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			p, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("rank.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}
