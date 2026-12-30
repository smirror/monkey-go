package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestCompiledClosureAndLazyParity(t *testing.T) {
	for _, source := range []string{
		"let a=1; fn f(x:i64)->i64{x+a}; f(41)",
		"fn g(x:i64){x+1}; fn f(a:i64,b:i64){a+g(b)}; (100, 20+f(10,11), g(1))",
		"fn make(x:i64)->fn(i64)->i64{fn(y:i64)->i64{x+y}};let add=make(40);add(2)",
		"let mut n=0;let inc=fn()->i64{n+=1;n};let read=fn()->i64{n};inc();inc();read()",
		"fn make()->fn()->i64{let mut n=0;fn()->i64{n+=1;n}};let a=make();let b=make();a();a();b()+a()",
		"let x=20;let f=fn(y:i64)->i64{x+y};let x=100;f(22)",
		"let mut f:fn()->i64=fn()->i64{1};let old=f;f=fn()->i64{42};old()+f()",
		"fn apply(f:fn(i64)->i64,x:i64)->i64{f(x)};apply(fn(n:i64)->i64{n+1},41)",
		"let f=fn(x:i64)->i64{x};let g=f;f==g",
		"let f=fn(x:i64)->i64{x};let g=fn(x:i64)->i64{x};f!=g",
		"fn skip(lazy x:i64)->i64{42};skip(1/0)",
		"let mut n=0;fn twice(lazy x:i64)->i64{x+x};twice(n+=1)*10+n",
		"fn twice(lazy x:i64)->i64{x+x};fn relay(lazy y:i64)->i64{twice(y)};let mut n=0;relay(n+=1)*10+n",
		"fn make(lazy x:i64)->fn()->i64{fn()->i64{x}};let mut n=0;let f=make(n+=1);f()*10+f()",
		"let f:fn(lazy i64)->i64=if true{fn(lazy x:i64)->i64{42}}else{fn(lazy x:i64)->i64{x}};f(1/0)",
		"fn sum(n:i64)->i64{let mut total=0;for i in range(n){let f=fn()->i64{i};total+=f()};total};sum(10)",
		"fn use(lazy x:i64)->i64{x+1}; use(if true{return 41}else{0})",
	} {
		t.Run(source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("closure.mk", source)
			p, reports := compiler.Compile(checked)
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("closure.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}

func TestCompiledLazyErrorIsNotMemoizedOrSuppressed(t *testing.T) {
	source := "fn f(lazy x:i64)->i64{x};f(1/0)"
	p, reports := compiler.Compile(engine.AnalyzeTypes("closure.mk", source))
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	got := vm.Run(p)
	want := engine.NewSession(engine.Options{Typed: true}).Execute("closure.mk", source)
	if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 || got.Diagnostics[0].Message != want.Diagnostics[0].Message {
		t.Fatal(got.Diagnostics, want.Diagnostics)
	}
}
