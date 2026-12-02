package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestUnitLiteral(t *testing.T) {
	p := New(lexer.NewWithFilename("unit.mk", "( )"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	expression := program.Statements[0].(*ast.ExpressionStatement).Expression
	unit, ok := expression.(*ast.UnitLiteral)
	if !ok {
		t.Fatalf("expected UnitLiteral, got %T", expression)
	}
	if unit.String() != "()" || unit.TokenLiteral() != "(" {
		t.Fatalf("unexpected literal: %s", unit.String())
	}
	span := unit.Span()
	if span.Start.Offset != 0 || span.End.Offset != 3 {
		t.Fatalf("incorrect source span: %+v", span)
	}
}

func TestBareReturn(t *testing.T) {
	for _, source := range []string{"return;", "return", "return; 42"} {
		p := New(lexer.New(source))
		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			t.Fatalf("%q: %v", source, p.Errors())
		}
		stmt := program.Statements[0].(*ast.ReturnStatement)
		if stmt.ReturnValue != nil || stmt.String() != "return;" {
			t.Fatalf("unexpected bare return: %s", stmt.String())
		}
	}
}

func TestReturnUnitInBlock(t *testing.T) {
	p := New(lexer.New("fn() { return }()"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	fn := call.Function.(*ast.FunctionLiteral)
	stmt := fn.Body.Statements[0].(*ast.ReturnStatement)
	if stmt.ReturnValue != nil {
		t.Fatalf("expected bare return: %s", stmt.String())
	}
}
