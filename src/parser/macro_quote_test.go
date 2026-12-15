package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestQuotedTemplateSyntax(t *testing.T) {
	for _, source := range []string{
		"macro add(x) quote { x+unquote(x) }",
		"let add=macro(x) quote { x+unquote(x) }",
	} {
		literal := parseMacroDeclaration(t, source)
		arg := literal.Parameters[0]
		body := literal.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
		bare := body.Left.(*ast.Identifier)
		splice := body.Right.(*ast.Identifier)
		if arg.Context == nil || arg.Symbol() != splice.Symbol() {
			t.Fatal("splice lost the parameter context")
		}
		if bare.Context != nil {
			t.Fatal("splice and bare name did not resolve separately")
		}
		checkSpanText(t, splice.Span(), "unquote(x)")
		checkSpanText(t, bare.Span(), "x")
		other := parseMacroDeclaration(t, source)
		if other.Parameters[0].Context == arg.Context {
			t.Fatal("templates shared a context")
		}
	}
}

func TestQuoteSyntaxErrors(t *testing.T) {
	for _, tc := range []struct{ body, span string }{
		{"unquote()", "unquote()"},
		{"unquote(y)", "unquote(y)"},
		{"unquote(x,x)", "unquote(x,x)"},
		{"unquote(x+1)", "unquote(x+1)"},
		{"unquote(unquote(x))", "unquote(unquote(x))"},
		{"fn(){unquote(print(42))}", "unquote(print(42))"},
		{"let inner=macro(){1}", "macro"},
	} {
		p := New(lexer.New("macro show(x) quote {" + tc.body + "}"))
		p.ParseProgram()
		if len(p.Diagnostics()) != 1 {
			t.Fatal(tc, p.Diagnostics())
		}
		checkSpanText(t, p.Diagnostics()[0].Span, tc.span)
	}
	p := New(lexer.New("macro bind(name:ident) quote {let name=1}"))
	p.ParseProgram()
	if len(p.Diagnostics()) != 1 {
		t.Fatal(p.Diagnostics())
	}
	checkSpanText(t, p.Diagnostics()[0].Span, "name")
}
