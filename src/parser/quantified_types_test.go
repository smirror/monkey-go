package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestQuantifiedCallableTypeSyntax(t *testing.T) {
	source := "let use: fn(fn[T](T)->T)->fn[U](U)->U = none()"
	program := parseLocatedProgram(t, source)
	annotation := program.Statements[0].(*ast.LetStatement).Name.Annotation
	input := annotation.Parameters[0].Type
	assertTypeSyntax(t, input.TypeParameters[0], "T", "T")
	assertTypeSyntax(t, annotation.Result.TypeParameters[0], "U", "U")
	if got := annotation.String(); got != "fn(fn[T](T) -> T) -> fn[U](U) -> U" {
		t.Fatal(got)
	}
}

func TestInvalidQuantifiedCallableTypes(t *testing.T) {
	for _, source := range []string{
		"let f: fn[](i64)->i64 = none()",
		"let f: fn[T,T](T)->T = none()",
		"let f: fn[T: Number](T)->T = none()",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Fatalf("accepted %s", source)
		}
	}
}
