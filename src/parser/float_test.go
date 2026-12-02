package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestFloatLiteral(t *testing.T) {
	p := New(lexer.NewWithFilename("float.mk", "1.25e-2"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	literal, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FloatLiteral)
	if !ok {
		t.Fatalf("unexpected literal: %#v", literal)
	}
	if literal.Value != 0.0125 {
		t.Fatalf("unexpected value: %g", literal.Value)
	}
	if literal.String() != "1.25e-2" {
		t.Fatalf("unexpected syntax: %q", literal.String())
	}
	span := literal.Span()
	if span.Start.Offset != 0 || span.End.Offset != 7 {
		t.Fatalf("unexpected range: %+v", span)
	}
	if span.Source.Name != "float.mk" {
		t.Fatalf("unexpected source: %+v", span.Source)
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
