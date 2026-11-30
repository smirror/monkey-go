package parser

import (
	"monkey-go/ast"
	"monkey-go/lexer"
	"testing"
)

func TestFloatLiteral(t *testing.T) {
	p := New(lexer.NewWithFilename("float.mk", "1.25e-2"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	literal, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FloatLiteral)
	if !ok || literal.Value != 0.0125 || literal.String() != "1.25e-2" {
		t.Fatalf("unexpected literal: %#v", literal)
	}
	if span := literal.Span(); span.Start.Offset != 0 || span.End.Offset != 7 || span.Source.Name != "float.mk" {
		t.Fatalf("unexpected span: %+v", span)
	}
}

func TestInvalidFloatLiterals(t *testing.T) {
	for _, input := range []string{".5", "1.", "1.2.3", "1e", "1e+", "1.0e999"} {
		t.Run(input, func(t *testing.T) {
			p := New(lexer.NewWithFilename("float.mk", input))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 || p.Diagnostics()[0].Span.Source.Name != "float.mk" {
				t.Fatalf("expected located syntax diagnostic for %q", input)
			}
		})
	}
}
