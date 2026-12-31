package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestTupleLiteralGrammar(t *testing.T) {
	for _, tc := range []struct {
		source, want string
		count        int
	}{
		{"(1,)", "(1,)", 1},
		{"(1, true)", "(1, true)", 2},
		{"(1, true,)", "(1, true)", 2},
		{"((1,), ())", "((1,), ())", 2},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			value := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral)
			assertTupleSyntax(t, value, tc.count, tc.want)
			checkSpanText(t, value.Span(), tc.source)
		})
	}
}

func TestTuplePreservesGroupingAndUnit(t *testing.T) {
	p := parseLocatedProgram(t, "(1); ()")
	if _, ok := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IntegerLiteral); !ok {
		t.Fatal("grouping became tuple")
	}
	if _, ok := p.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.UnitLiteral); !ok {
		t.Fatal("Unit became tuple")
	}
}

func TestMalformedTupleLiteral(t *testing.T) {
	for _, source := range []string{"(,)", "(1,,2)", "(1,2", "(1,2 3)", "(1, +)"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("malformed tuple accepted")
			}
		})
	}
}

func assertTupleSyntax(t *testing.T, value *ast.TupleLiteral, count int, want string) {
	t.Helper()
	if len(value.Elements) != count {
		t.Fatal("incorrect arity")
	}
	if value.String() != want {
		t.Fatal(value.String())
	}
	if value.TokenLiteral() != "(" {
		t.Fatal("missing opening token")
	}
}
