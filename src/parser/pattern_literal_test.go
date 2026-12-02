package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestScalarPatternSyntax(t *testing.T) {
	for _, source := range []string{"true", "false", "()", "42", "-42", "1.5", "-1.5", "\"text\""} {
		t.Run(source, func(t *testing.T) {
			program := parseLocatedProgram(t, "match x { " + source + " => 1, _ => 0 }")
			pattern := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression).Arms[0].Pattern
			if pattern.Kind != ast.LiteralPattern {
				t.Fatal("not a literal pattern")
			}
			checkSpanText(t, pattern.Span(), source)
		})
	}
}

func TestRejectNonliteralPatterns(t *testing.T) {
	for _, source := range []string{"-x", "-true", "(1)", "[1]", "1 + 1", "f(1)"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New("match x { " + source + " => 1, _ => 0 }"))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted nonliteral pattern")
			}
		})
	}
}
