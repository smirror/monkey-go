package parser

import (
	"monkey-go/src/lexer"
	"testing"
)

func TestTrailingCommasInLists(t *testing.T) {
	for _, source := range []string{
		"[1,]", "[1, 2; 3, 4,]", "fn f(a, b,) { a + b }", "f(1, 2,)",
		"let x: Box<A, B,> = value", "let x: Tensor<i64, 3,> = value", "id<i64, String,>(1)",
		"fn<T, U,>(x: T, y: U,) -> T { x }",
		"interface R { first(self, n: i64,) -> i64, second(self) -> i64, }",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if d := p.Diagnostics(); len(d) != 0 {
				t.Fatalf("expected trailing comma to parse: %v", d)
			}
		})
	}
}
