package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestWideIntegerLiteralSyntax(t *testing.T) {
	for _, source := range []string{
		"9223372036854775808",
		"18446744073709551615",
		"170141183460469231731687303715884105728",
		"340282366920938463463374607431768211455",
	} {
		program := parseLocatedProgram(t, source)
		n, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.WideIntegerLiteral)
		if !ok || n.Magnitude != source || n.String() != source {
			t.Fatal("wide literal was truncated", source)
		}
		checkSpanText(t, n.Span(), source)
	}
	for _, source := range []string{"340282366920938463463374607431768211456", "9999999999999999999999999999999999999999999999999999999999999", "08"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatal("invalid magnitude accepted", source)
		}
	}
}
