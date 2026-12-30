package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestDirectFunctionsMatchInterpreter(t *testing.T) {
	for _, source := range []string{
		"fn add(x:i64,y:i64)->i64{x+y}; add(20,22)",
		"fn f(n:i64)->i64{if(n<=1){n}else{f(n-1)+f(n-2)}}; f(10)",
		"fn inc(x:i64)->i64{x+1}; fn twice(x:i64)->i64{inc(inc(x))}; twice(40)",
		"fn sum(n:i64)->i64{let mut s=0; for i in range(n){s+=i}; s}; sum(100)",
		"fn f(n:i64)->i64{while(true){if(n==1){return 42};return 0}; 0}; 1+f(1)",
		"fn f(x:i64)->i64{x+1}; fn g(x:i64)->i64{f(x)}; fn f(x:i64)->i64{x+2}; g(41)",
		"fn f(x:i64)->i64{let mut n=x;n+=2;n}; f(20)+f(18)",
	} {
		t.Run(source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("fn.mk", source)
			p, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			actual := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("fn.mk", source)
			if len(actual.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatalf("VM %v; interpreter %v", actual.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, actual.Value, want.Value)
		})
	}
}

func TestDirectFunctionBoundaries(t *testing.T) {
	for _, source := range []string{
		"fn<T>(x:T)->T{x}",
		"fn f<T>(x:T)->T{x}; let alias=f;alias(42)",
	} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("fn.mk", source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		if result := vm.Run(p); len(result.Diagnostics) != 0 {
			t.Fatal(source, result.Diagnostics)
		}
	}
	p, reports := compiler.Compile(engine.AnalyzeTypes("fn.mk", "fn f(x:i64)->i64{f(x)}; f(0)"))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	if r := vm.Run(p); len(r.Diagnostics) != 1 || r.Diagnostics[0].Message != "call stack overflow" {
		t.Fatalf("got %v", r.Diagnostics)
	}
}
