package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestCompiledGenericSpecialization(t *testing.T) {
	for _, source := range []string{
		`fn id<T>(x:T)->T{x}; id(42)`,
		`fn id<T>(x:T)->T{x}; id<i64>(42)`,
		`fn id<T>(x:T)->T{x}; id<String>("x")=="x" && id<Bool>(true)`,
		`fn id<T>(x:T)->T{x}; fn twice<T>(x:T)->T{id(id(x))}; twice(42)`,
		`fn repeat<T>(x:T,n:i64)->T{if(n==0){x}else{repeat<T>(x,n-1)}};repeat(42,3)`,
		`let mut n=0;fn keep<T>(x:T)->T{n+=1;x};keep(true);keep(42)+n`,
		`fn id<T>(x:T)->T{x};let f:fn(i64)->i64=id;f(42)`,
		`fn make<T>(x:T)->fn()->T{fn()->T{x}};let f=make(42);f()`,
		`fn twice<T>(lazy x:T)->T{x;x};let mut n=0;twice(n+=1)*10+n`,
		`fn id<T>(x:T)->T{x};type Score u8;let s:Score=42;u8(id(s))`,
		`fn id<T>(x:T)->T{x};let a:fn(i64)->i64=id;let b:fn(i64)->i64=id;a==b`,
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("generic.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("generic.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}

func TestSpecializationCacheUsesCheckedSignature(t *testing.T) {
	source := `fn id<T>(x:T)->T{x};id(1);id(2);id(true);id<Bool>(false)`
	p, reports := compiler.Compile(engine.AnalyzeTypes("generic.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	if len(p.Templates) != 1 || len(p.Functions) != 2 {
		t.Fatalf("got %d templates and %d instances", len(p.Templates), len(p.Functions))
	}
}
func TestPolymorphicClosures(t *testing.T) {
	for source, want := range map[string]string{
		`fn id<T>(x:T)->T{x};fn use(f:fn<U>(U)->U)->String{f(1);f("text")};use(id)`:                                  "text",
		`fn make()->fn<T>(T)->T{fn<U>(x:U)->U{x}};let f=make();(f(42),f<Bool>(true))`:                                "(42, true)",
		`fn make()->fn<T>(T)->T{fn<U>(x:U)->U{x}};make()(42)`:                                                        "42",
		`fn id<T>(x:T)->T{x};let alias=id;(alias(42),alias("text"))`:                                                 "(42, text)",
		`let (f,_)=(fn<T>(x:T)->T{x},true); f<String>("text")`:                                                       "text",
		`fn id<T>(x:T)->T{x};let a=fn<U>(x:U)->U{x};let mut f:fn<V>(V)->V=id;let old=f;f=a;(old==f,f(42),old(true))`: "(false, 42, true)",
		`let mut n=0;fn keep<T>(x:T)->T{n+=1;x};let f=keep;([42].map(f),f(true),n)`:                                  "([42], true, 2)",
		`fn make<T>(x:T)->fn<U>(U)->T{fn<V>(y:V)->T{x}};let f=make(42);let g=make("x");(f(0),g(true),g(42))`:         "(42, x, x)",
		`fn make(x:i64)->fn<T>(T)->i64{fn<U>(y:U)->i64{x}};let f=make(1);let g=make(2);(f(true),g(true),f==g)`:       "(1, 2, false)",
		`fn use(f:fn<T>(T)->T)->i64{f(42)};use(fn<U>(x:U)->U{x})`:                                                    "42",
		`fn id(x){x};(id(1),id(true))`:                                                                               "(1, true)",
		`struct Box<T>{value:T};impl Box{f<U>(x:U)->U{x}};let f=Box<i64>.f;(f(42),f(true))`:                          "(42, true)",
	} {
		t.Run(source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("generic.mk", source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			p, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			if len(got.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics)
			}
			if got.Value.Inspect() != want {
				t.Fatal(got.Value.Inspect(), want)
			}
			ref := engine.NewSession(engine.Options{Typed: true}).Execute("generic.mk", source)
			if len(ref.Diagnostics) != 0 {
				t.Fatal(ref.Diagnostics)
			}
			assertSameValue(t, got.Value, ref.Value)
		})
	}
}
func TestPolymorphicGrowthIsBounded(t *testing.T) {
	source := `let mut f:fn<T>(T)->i64=fn<U>(x:U)->i64{0};f=fn<V>(x:V)->i64{f([x])};f(1)`
	checked := engine.AnalyzeTypes("growth.mk", source)
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	if p, reports := compiler.Compile(checked); p != nil || len(reports) != 1 || reports[0].Message != "generic specialization exceeds size or depth limit" {
		t.Fatal(reports)
	}
}
