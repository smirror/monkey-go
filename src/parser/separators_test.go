package parser

import (
	"monkey-go/src/lexer"
	"testing"
)

func TestRequiredSeparators(t *testing.T) {
	for _, src := range []string{
		"[1,]", "f(1,)", "fn(x,) {}", "id<i64,>(1)", "let x: Array<i64,> = [1]",
		"match v { Some(x,) => x, None => 0 }", "match v { Result.Ok(x,) => x }",
		"match x { true => 1\nfalse => 2 }",
		"match x { true => if y { 1 } else { 0 } false => 2 }",
		"match x { true => P{x:1} false => P{x:2} }",
		"match x { true => { 1 },, false => 2 }",
		"interface R { a(self)->i64 b(self)->i64 }",
		"interface R { a(self)->i64\nb(self)->i64 }",
		"interface R { a(self)->i64,, b(self)->i64 }",
		"interface R { a(self)->i64, }",
		"match x { true => { 1 }\nfalse => { 2 } }",
		"match x { true => { 1 }; false => 2 }",
	} {
		p := New(lexer.New(src))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Errorf("accepted %q without a valid separator", src)
		}
	}
}
