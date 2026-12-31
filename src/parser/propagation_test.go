package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestPostfixPropagationPrecedence(t *testing.T) {
	p := parseLocatedProgram(t, "get(xs,i)? + 1")
	infix := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	propagation := infix.Left.(*ast.PropagateExpression)
	if _, ok := propagation.Operand.(*ast.CallExpression); !ok {
		t.Fatal("call was not operand")
	}
	checkSpanText(t, propagation.Span(), "get(xs,i)?")
	if propagation.TokenLiteral() != "?" {
		t.Fatal("missing question token")
	}
}

func TestNestedPostfixPropagation(t *testing.T) {
	p := parseLocatedProgram(t, "x??")
	outer := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if _, ok := outer.Operand.(*ast.PropagateExpression); !ok {
		t.Fatal("nested postfix lost")
	}
}

func TestHoleExpressionAndPostfixPropagation(t *testing.T) {
	program := parseLocatedProgram(t, "let result = ?body_2? + ?x;")
	sum := program.Statements[0].(*ast.LetStatement).Value.(*ast.InfixExpression)
	propagation := sum.Left.(*ast.PropagateExpression)
	hole := propagation.Operand.(*ast.HoleExpression)
	if hole.Name != "body_2" || hole.TokenLiteral() != "?" {
		t.Fatalf("unexpected hole name %q or token %q", hole.Name, hole.TokenLiteral())
	}
	if got := hole.String(); got != "?body_2" {
		t.Fatalf("hole rendered as %q", got)
	}
	checkSpanText(t, hole.Token.Span, "?")
	checkSpanText(t, hole.Span(), "?body_2")
	checkSpanText(t, propagation.Span(), "?body_2?")
	if sum.Right.(*ast.HoleExpression).Name != "x" {
		t.Fatal("missing right-hand hole")
	}
	if roundTrip := parseLocatedProgram(t, program.String()); roundTrip.String() != program.String() {
		t.Fatalf("round trip changed %q to %q", program, roundTrip)
	}
}

func TestHoleRequiresAdjacentIdentifier(t *testing.T) {
	for _, source := range []string{"?", "x + ?", "? x", "?\nx", "?/*gap*/x", "?1", "?true", "??x"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Diagnostics()) == 0 {
			t.Errorf("accepted invalid hole %q", source)
		}
	}
}
