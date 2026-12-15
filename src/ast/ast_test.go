package ast

import (
	"monkey-go/src/token"
	"testing"
)

func TestString(t *testing.T) {
	program := &Program{
		Statements: []Statement{
			&LetStatement{
				Token: token.Token{Type: token.LET, Literal: "let"},
				Name: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "myVar"},
					Value: "myVar",
				},
				Value: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "anotherVar"},
					Value: "anotherVar",
				},
			},
		},
	}

	if program.String() != "let myVar = anotherVar;" {
		t.Errorf("program.String() wrong. got=%q", program.String())
	}
}

func TestFloatLiteralSyntax(t *testing.T) {
	literal := &FloatLiteral{Token: token.Token{Type: token.FLOAT, Literal: "1.250e+2"}, Value: 125}
	literal.expressionNode()
	if got := literal.TokenLiteral(); got != "1.250e+2" {
		t.Fatalf("token literal = %q", got)
	}
	if got := literal.String(); got != "1.250e+2" {
		t.Fatalf("string = %q", got)
	}
}
func TestFunctionDisplay(t *testing.T) {
	params := []*Identifier{{Value: "x", ByName: true}, {Value: "y", Mutable: true}}
	if got := FunctionDisplay(params, &BlockStatement{}); got != "fn(lazy x,mut y){\n\n}" {
		t.Fatal(got)
	}
}
