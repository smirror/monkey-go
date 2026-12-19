package parser

import (
	"monkey-go/src/lexer"
	"testing"
)

func TestTrailingCommaLists(t *testing.T) {
	for _, src := range []string{
		"fn name(x,) {}", "fn(lazy x,) {}", "fn(x: i64,) {}", "macro(name: ident,) {}",
		"fn[T,]() {}", "enum E[T,]{A}", "let x: Array[i64,] = [1,]",
		"interface R { read(self, x: i64,) -> i64 }", "let f: fn(i64,) -> i64 = id",
		"fn f(x: Tensor[i64, 2,]) { x }", "match v { Some(x,) => x, None => 0 }",
		"f(1, /* last */ )", "a[1, 2](3,)",
	} {
		parseLocatedProgram(t, src)
	}
	for _, src := range []string{
		"f(,)", "f(1,,)", "fn(,) {}", "[,]", "[1,,2]", "a[0,]", "a[0,](1)",
		"id[T,,](1)", "fn f(x: Tensor[i64,2,,]) {}", "let f: fn(,) -> i64 = id",
		"match v { Some(,) => 1 }", "match v { Result.Ok(x,y) => x }",
	} {
		p := New(lexer.New(src))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestRequiredSeparators(t *testing.T) {
	for _, src := range []string{
		"match x { true => 1\nfalse => 2 }",
		"match x { true => if y { 1 } else { 0 } false => 2 }",
		"match x { true => P{x:1} false => P{x:2} }",
		"match x { true => { 1 },, false => 2 }",
		"interface R { a(self)->i64 b(self)->i64 }",
		"interface R { a(self)->i64,\nb(self)->i64 }",
	} {
		p := New(lexer.New(src))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Errorf("accepted %q without a valid separator", src)
		}
	}
}
