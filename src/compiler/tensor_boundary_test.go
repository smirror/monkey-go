package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

func TestTensorRankOneVMParity(t *testing.T){
	for _,source:=range []string{
		"let a:Tensor[i64,1]=[1,2]; a",
		"let a:Tensor[i64,1]=[1,2]; a[-1]",
		"fn f(a:Tensor[i64,1])->Tensor[i64,1]{a}; f([42])",
		"alias Values[T]=Tensor[T,1]; let a:Values[u8]=[42]; a",
		"let a:Tensor[i64,1]=[1]; for x in a {x}; a",
	}{
		p,reports:=compiler.Compile(engine.AnalyzeTypes("rank.mk",source))
		if len(reports)!=0{t.Fatal(reports)}
		got:=vm.Run(p)
		want:=engine.NewSession(engine.Options{Typed:true}).Execute("rank.mk",source)
		if len(got.Diagnostics)!=0||len(want.Diagnostics)!=0{t.Fatal(got.Diagnostics,want.Diagnostics)}
		assertSameValue(t,got.Value,want.Value)
	}
}

func TestTensorVMRejectsUnimplementedRepresentation(t *testing.T){
	for _,source:=range []string{
		"let t:Tensor[i64]=[42]; t",
		"let t:Tensor[i64]=[42]; 0",
		"fn f(x:Tensor[i64])->i64{42}; f([1])",
		"fn f()->Tensor[i64]{[42]}; f()",
		"let a:Array[Tensor[i64]]=[[42]]; a",
		"let x=some([42]); let t:Option[Tensor[i64]]=x; t",
		"Tensor.zeros[i64]([1,1,1])",
		"Tensor.zeros[i64]([])",
	}{
		t.Run(source,func(t *testing.T){
			checked:=engine.AnalyzeTypes("rank.mk",source)
			if len(checked.Diagnostics)!=0{t.Fatal(checked.Diagnostics)}
			p,reports:=compiler.Compile(checked)
			if p!=nil||len(reports)!=1{
				t.Fatalf("unexpected compilation result: %v %v",p,reports)
			}
			if !strings.Contains(reports[0].Message,"Tensor requires interpreter"){
				t.Fatal(reports)
			}
		})
	}
}
