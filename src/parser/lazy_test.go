package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestLazyFunctionParameters(t *testing.T) {
	p := New(lexer.New("fn(lazy first, second, lazy third, lazy) { first + second }"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	names := []string{"first", "second", "third", "lazy"}
	modes := []bool{true, false, true, false}
	if len(fn.Parameters) != len(names) {
		t.Fatalf("parameter count = %d, want %d", len(fn.Parameters), len(names))
	}
	for i, param := range fn.Parameters {
		if param.Value != names[i] || param.ByName != modes[i] {
			t.Errorf("parameter %d = %s, by-name=%t", i, param.Value, param.ByName)
		}
		if param.String() != names[i] {
			t.Errorf("identifier name includes modifier: %s", param.String())
		}
	}
	if !strings.HasPrefix(fn.String(), "fn(lazy first, second, lazy third, lazy)") {
		t.Fatalf("function rendering lost parameter mode: %s", fn.String())
	}
	copied := ast.Rewrite(fn, func(n ast.Node) (ast.Node, bool) { return n, true }).(*ast.FunctionLiteral)
	if copied.String() != fn.String() || !copied.Parameters[0].ByName {
		t.Fatal("AST rewrite lost the lazy modifier")
	}
}

func TestLazyIsContextual(t *testing.T) {
	for _, input := range []string{"let lazy = 7; lazy;", "fn(lazy) { lazy }", "macro(lazy) { lazy }", "fn(lazy lazy) { lazy }"} {
		t.Run(input, func(t *testing.T) {
			p := New(lexer.New(input))
			p.ParseProgram()
			checkParserErrors(t, p)
		})
	}
}

func TestInvalidLazyParameters(t *testing.T) {
	for _, input := range []string{"fn(lazy x y) {}", "fn(lazy x,,) {}", "fn(lazy 1) {}", "macro(lazy x) {}"} {
		t.Run(input, func(t *testing.T) {
			p := New(lexer.New(input))
			p.ParseProgram()
			if len(p.Errors()) == 0 {
				t.Fatal("expected a syntax error")
			}
		})
	}
}
