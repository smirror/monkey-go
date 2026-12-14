package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestVMDestructureDeclarations(t *testing.T) {
	for _, source := range []string{
		`let (a,b)=(20,22); a+b`,
		`let (a,b)=(20,22)`,
		`let mut ((a,_),b)=((1,true),2); a+=b; a`,
		`let (a,())=(42,()); a`,
		`let (a,)=(42,); a`,
		`let (_,_)=(1,true)`,
		`let a=20; let (a,b)=(a,22); a+b`,
		`let mut n=0; fn pair(){n+=1;(20,22)}; let (a,b)=pair(); (a+b,n)`,
		`fn sum(p:(i64,i64))->i64{let (a,b)=p; a+b}; sum((20,22))`,
		`let (f,n)=(fn(x:i64)->i64{x+1},41); f(n)`,
		`let mut (a,b)=(20,22); let f=fn(){a+b}; a+=1; f()`,
		`let (a,b)=if true {(20,22)}else{(0,0)}; a+b`,
	} {
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func TestVMDestructureLoops(t *testing.T) {
	for _, source := range []string{
		`let mut total=0; for ((a,b),_) in [((20,22),true)]{total+=a+b}; total`,
		`let mut total=0; for mut (a,b) in [(20,22)]{a+=1;total+=a+b}; total`,
		`let mut f=fn(){0}; let mut g=fn(){0}; for (a,b) in [(1,2),(3,4)]{if a==1{f=fn(){a+b}}else{g=fn(){a+b}}}; (f(),g())`,
		`let mut calls=0; fn items(){calls+=1;[(1,2),(3,4)]};let mut total=0; outer:for (a,b) in items(){for i in [0]{if a==1{continue outer};total+=a+b;break outer}}; (total,calls)`,
		`let a=42; for (a,b) in [(1,2)]{a+b}; a`,
		`let items:Array[(i64,i64)]=[]; let mut total=0; for (a,b) in items{total+=a+b}; total`,
		`fn sum(items:Array[(i64,i64)])->i64{let mut total=0;for (a,b) in items{total+=a+b};total};sum([(20,22)])`,
	} {
		t.Run(source,func(t *testing.T){assertDestructureParity(t,source)})
	}
}

func assertDestructureParity(t *testing.T, source string) {
	t.Helper()
	p, reports := compiler.Compile(engine.AnalyzeTypes("pattern.mk",source))
	if len(reports)!=0 {
		t.Fatal(reports)
	}
	got:=vm.Run(p)
	want:=engine.NewSession(engine.Options{Typed:true}).Execute("pattern.mk",source)
	if len(got.Diagnostics)!=0 || len(want.Diagnostics)!=0 {
		t.Fatal(got.Diagnostics,want.Diagnostics)
	}
	assertSameValue(t,got.Value,want.Value)
}

func TestVMRejectsInvalidDestructureSource(t *testing.T) {
	for _, source := range []string{
		`let (a,b)=(1,2,3)`,
		`for (a,b) in [1,2]{}`,
		`let (a,a)=(1,2)`,
		`let (a,())=(1,true)`,
		`for (a,b) in [(1,2)]{a=3}`,
		`for (a,b) in [(1,2)]{};a`,
		`for (a,b) in [(1,2)].iter(){a+b}`,
	} {
		t.Run(source,func(t *testing.T){
			if p,reports:=compiler.Compile(engine.AnalyzeTypes("pattern.mk",source));p!=nil || len(reports)==0 {
				t.Fatal("invalid or unsupported pattern compiled")
			}
		})
	}
}
