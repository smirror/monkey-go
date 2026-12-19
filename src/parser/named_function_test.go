package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"testing"
)

func TestNamedFunctionDeclarationSyntax(t *testing.T) {
	source := "fn read[T: Reader](lazy x: T) -> i64 { x.read() };"
	program := parseLocatedProgram(t, source+" method Point.read(self) { self.x } read(p)")
	if len(program.Statements) != 3 {
		t.Fatalf("expected three statements, got %d", len(program.Statements))
	}
	decl, ok := program.Statements[0].(*ast.LetStatement)
	if !ok || decl.Mutable || decl.Constant || decl.Name.Value != "read" || decl.Token.Type != token.LET {
		t.Fatalf("expected immutable binding, got %#v", program.Statements[0])
	}
	fn, ok := decl.Value.(*ast.FunctionLiteral)
	if !ok || len(fn.TypeParameters) != 1 || len(fn.Parameters) != 1 ||
		fn.TypeParameters[0].String() != "T: Reader" || !fn.Parameters[0].ByName ||
		fn.Parameters[0].Annotation.String() != "T" || fn.ReturnType.String() != "i64" {
		t.Fatalf("function header lost: %#v", decl.Value)
	}
	checkSpanText(t, decl.Span(), source)
	checkSpanText(t, decl.Name.Span(), "read")
	checkSpanText(t, fn.Span(), source[:len(source)-1])
	checkSpanText(t, fn.Body.Span(), "{ x.read() }")
	if _, ok := program.Statements[1].(*ast.MethodStatement); !ok {
		t.Fatal("qualified method parsed as a named function")
	}
}

func TestNamedFunctionDeclarationRejectsMalformedSyntax(t *testing.T) {
	for _, source := range []string{
		"fn name", "fn name[]() {}", "fn name[T:]() {}",
		"fn name(x,,) {}", "fn name() -> {}", "fn name()",
		"fn name() {", "let f = fn name() {}",
		"while true { fn name() { break; } }",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatalf("accepted malformed declaration: %q", source)
			}
		})
	}
}
