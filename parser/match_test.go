package parser

import (
	"monkey-go/ast"
	"monkey-go/lexer"
	"testing"
)

func TestMatchSyntaxAndLocations(t *testing.T) {
	source := "match some(none()) { Some(Some(x)) => x, Some(None) => { 0 }, None => -1, _ => 2, }"
	program := parseLocatedProgram(t, source)
	m := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if len(m.Arms) != 4 || m.Arms[0].Pattern.Kind != ast.SomePattern || len(m.Arms[0].Pattern.Binders()) != 1 {
		t.Fatal("incorrect match AST")
	}
	checkSpanText(t, m.Arms[0].Pattern.Span(), "Some(Some(x))")
	checkSpanText(t, m.Arms[1].Pattern.Span(), "Some(None)")
	checkSpanText(t, m.Arms[2].Pattern.Span(), "None")
	if m.Arms[2].Body.Statements[0].(*ast.ExpressionStatement).Expression.String() != "(-1)" {
		t.Fatal("expression arm missing")
	}
}
func TestMalformedMatch(t *testing.T) {
	for _, source := range []string{
		"match 1 {}", "match 1 { _ 1 }", "match 1 { Some() => 1 }",
		"match 1 { None => }", "match 1 { Some(x,y) => 1 }",
		"match 1 { -x => 1 }", "match 1 { _ => 1 _ => 2 }",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted malformed match")
			}
		})
	}
}
