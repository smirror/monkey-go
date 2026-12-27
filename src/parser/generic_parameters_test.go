package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestExplicitGenericParameterSyntax(t *testing.T) {
	source := "fn<T, U>(lazy x: T, y: Array<U>) -> Option<T> { some(x) }"
	program := parseLocatedProgram(t, source)
	fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if len(fn.TypeParameters) != 2 {
		t.Fatal("missing generic declarations")
	}
	assertTypeSyntax(t, fn.TypeParameters[0], "T", "T")
	assertTypeSyntax(t, fn.TypeParameters[1], "U", "U")
	assertTypeSyntax(t, fn.Parameters[1].Annotation, "Array<U>", "Array<U>")
	assertTypeSyntax(t, fn.ReturnType, "Option<T>", "Option<T>")
	if !strings.HasPrefix(fn.String(), "fn<T, U>(") {
		t.Fatal(fn.String())
	}
}

func TestMalformedExplicitGenericParameters(t *testing.T) {
	for _, source := range []string{
		"fn<>() {}", "fn<T,T>() {}", "fn<T,,>() {}",
		"fn<T:>() {}", "fn<T: Number +,>() {}", "fn<T: Number | Other>() {}", "fn<T: Number<U>>() {}", "fn<T<U>>() {}", "fn[T() {}",
		"macro<T>() {}", "fn<T, 1>() {}",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatalf("accepted malformed type parameter list: %s", source)
			}
		})
	}
}

func TestGenericNamesDoNotChangeSubscriptGrammar(t *testing.T) {
	program := parseLocatedProgram(t, "f<T>(1)")
	call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if _, ok := call.Function.(*ast.IndexExpression); !ok {
		t.Fatalf("ordinary subscript call changed: %T", call.Function)
	}
}
