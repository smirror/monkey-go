package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestHashLiteralRetainsDuplicateOrder(t *testing.T) {
	p := New(lexer.New("{\"b\":1,\"a\":2,\"b\":3}"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	h := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.HashMapLiteral)
	for i, want := range []string{"b", "a", "b"} {
		if h.Pairs[i].Key.String() != want || h.Pairs[i].Value.(*ast.IntegerLiteral).Value != int64(i+1) {
			t.Fatal("pair order changed")
		}
	}
}
