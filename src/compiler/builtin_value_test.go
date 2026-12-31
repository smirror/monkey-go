package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestCompiledPreludeValueParity(t *testing.T) {
	for _, source := range []string{
		`let convert:fn(String)->i64=int;convert("42")`,
		`fn apply(f:fn(String)->i64,x:String)->i64{f(x)};apply(int,"42")`,
		`let convert:fn(i64)->f64=float;convert(42)`,
		`let convert:fn(i64)->String=string;convert(42)`,
		`let mut convert:fn(String)->i64=int;convert=fn(x:String)->i64{42};convert("ignored")`,
		`let a:fn(String)->i64=int;let b:fn(String)->i64=int;a==b`,
		`type(42)`,
		`let v:Option<i64>=some(42);v`,
		`let v:Option<i64>=none();v`,
		`let v:Result<i64,String>=ok(42);v`,
		`let v:Result<i64,String>=err("bad");v`,
		`let int=fn(x:i64)->i64{x+1};int(41)`,
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("builtin.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("builtin.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}

func TestCompiledUserCallErrorTraceParity(t *testing.T) {
	for _, source := range []string{
		`fn inner(x:i64)->i64{1/x};fn outer(x:i64)->i64{inner(x)};outer(0)`,
		`fn pass(lazy x:i64)->i64{x};pass(1/0)`,
		`fn down(x:i64)->i64{if x==0{1/x}else{down(x-1)}};down(3)`,
		`fn fail(x:i64)->i64{1/x};fn pass(lazy x:i64)->i64{x};pass(fail(0))`,
		`fn fail(x:i64)->i64{1/x};fn outer(){[1,0].map(fn(x){fail(x)})};outer()`,
		`fn pass(x:i64)->i64{x};pass(1/0)`,
		`let f=fn(x:i64)->i64{1/x};f(0)`,
		`let convert:fn(String)->i64=int;fn parse(x:String)->i64{convert(x)};parse("bad")`,
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("trace.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("trace.mk", source)
			if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			a, b := got.Diagnostics[0], want.Diagnostics[0]
			if a.Kind != b.Kind || a.Message != b.Message || a.Span.Start != b.Span.Start || len(a.Stack) != len(b.Stack) {
				t.Fatalf("got %+v; want %+v", a, b)
			}
			for i, frame := range a.Stack {
				if frame.Name != b.Stack[i].Name || frame.Span.Start != b.Stack[i].Span.Start {
					t.Fatalf("got stack %+v; want %+v", a.Stack, b.Stack)
				}
			}
		})
	}
}
