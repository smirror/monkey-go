package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestCompiledGenericSpecialization(t *testing.T){
	for _,source:=range []string{
		`fn id[T](x:T)->T{x}; id(42)`,
		`fn id[T](x:T)->T{x}; id[i64](42)`,
		`fn id[T](x:T)->T{x}; id[String]("x")=="x" && id[Bool](true)`,
		`fn id[T](x:T)->T{x}; fn twice[T](x:T)->T{id(id(x))}; twice(42)`,
		`fn repeat[T](x:T,n:i64)->T{if(n==0){x}else{repeat[T](x,n-1)}};repeat(42,3)`,
		`let mut n=0;fn keep[T](x:T)->T{n+=1;x};keep(true);keep(42)+n`,
		`fn id[T](x:T)->T{x};let f:fn(i64)->i64=id;f(42)`,
		`fn make[T](x:T)->fn()->T{fn()->T{x}};let f=make(42);f()`,
		`fn twice[T](lazy x:T)->T{x;x};let mut n=0;twice(n+=1)*10+n`,
		`fn id[T](x:T)->T{x};type Score=u8;let s:Score=42;u8(id(s))`,
		`fn id[T](x:T)->T{x};let a:fn(i64)->i64=id;let b:fn(i64)->i64=id;a==b`,
	}{
		t.Run(source,func(t *testing.T){
			p,reports:=compiler.Compile(engine.AnalyzeTypes("generic.mk",source))
			if len(reports)!=0{t.Fatal(reports)}
			got:=vm.Run(p)
			want:=engine.NewSession(engine.Options{Typed:true}).Execute("generic.mk",source)
			if len(got.Diagnostics)!=0||len(want.Diagnostics)!=0{t.Fatal(got.Diagnostics,want.Diagnostics)}
			assertSameValue(t,got.Value,want.Value)
		})
	}
}

func TestSpecializationCacheUsesCheckedSignature(t *testing.T){
	source:=`fn id[T](x:T)->T{x};id(1);id(2);id(true);id[Bool](false)`
	p,reports:=compiler.Compile(engine.AnalyzeTypes("generic.mk",source))
	if len(reports)!=0{t.Fatal(reports)}
	if len(p.Templates)!=1||len(p.Functions)!=2{t.Fatalf("got %d templates and %d instances",len(p.Templates),len(p.Functions))}
}
