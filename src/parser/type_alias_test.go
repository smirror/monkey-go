package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestContextualTypeAliasGrammar(t *testing.T) {
	source := "type Entry = Tuple[i64, String]; type(42);"
	p := parseLocatedProgram(t, source)
	decl := p.Statements[0].(*ast.TypeAliasStatement)
	if decl.Name.Literal != "Entry" {
		t.Fatal("missing type alias name")
	}
	assertTypeSyntax(t, decl.Target, "Tuple[i64, String]", "Tuple[i64, String]")
	checkSpanText(t, decl.Span(), "type Entry = Tuple[i64, String];")
	call := p.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if call.Function.String() != "type" {
		t.Fatal("type builtin became reserved")
	}
}

func TestTypeAliasSyntaxErrors(t *testing.T) {
	for _, source := range []string{"type Name", "type Name = ", "type Name[T] = T"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted malformed type alias")
			}
		})
	}
}
