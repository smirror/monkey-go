package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestContractSyntax(t *testing.T) {
	const src = "fn requires(ensures:i64)->i64 requires { ensures < 4 } ensures(r) { r == ensures } { ensures }; fn g(){1}"
	p := New(lexer.NewWithFilename("two.mk", src))
	program := p.ParseProgram()
	if len(p.Diagnostics()) != 0 || len(program.Statements) != 2 {
		t.Fatalf("declarations: %v %v", program, p.Diagnostics())
	}
	fn := program.Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral)
	c := fn.Contract
	if c == nil || c.Result.Value != "r" {
		t.Fatalf("missing result: %v", c)
	}
	span := c.Span()
	if got := src[span.Start.Offset:span.End.Offset]; got != "requires { ensures < 4 } ensures(r) { r == ensures }" {
		t.Fatalf("clause range %q", got)
	}
	checkContractCopy(t, fn)
}

func checkContractCopy(t *testing.T, fn *ast.FunctionLiteral) {
	t.Helper()
	c := fn.Contract
	copyFn := ast.Modify(fn, func(node ast.Node) ast.Node { return node }).(*ast.FunctionLiteral)
	copyFn.Contract.Result.Value = "changed"
	if c.Result.Value != "r" || copyFn.Contract.Requires == c.Requires {
		t.Fatal("shared contract syntax")
	}
	if !strings.Contains(fn.String(), "ensures(r)") {
		t.Fatal(fn)
	}
}

func TestContractSyntaxErrors(t *testing.T) {
	for _, tc := range []struct{ clause, message string }{
		{"ensures(x){true}", "shadows"},
		{"ensures(r){true} requires{true}", "misplaced"},
		{"requires{true} requires{true}", "duplicate"},
		{"ensures(r){true} ensures(s){true}", "duplicate"},
		{"ensures {true}", "binder"},
		{"ensures(r,s){true}", "single result binder"},
		{"requires{print(x)}", "pure"},
		{"requires{true;false}", "pure"},
		{"requires{x=1}", "pure"},
		{"requires{x+=1}", "pure"},
		{"requires{}", "pure"},
	} {
		assertContractError(t, "fn f(x:i64)->i64 "+tc.clause+" { x }", tc.message)
	}
}

func TestContractRequiresExplicitEagerSignature(t *testing.T) {
	for _, signature := range []string{"fn f(x)->i64", "fn f(lazy x:i64)->i64", "fn f(mut x:i64)->i64", "fn f[T](x:T)->T", "fn f(x:i64)"} {
		assertContractError(t, signature+" requires{true}{x}", "monomorphic")
	}
}

func assertContractError(t *testing.T, source, message string) {
	t.Helper()
	p := New(lexer.NewWithFilename("invalid.mk", source))
	p.ParseProgram()
	if !strings.Contains(strings.Join(p.Errors(), " "), message) {
		t.Errorf("expected %s for %s: %v", message, source, p.Errors())
	}
}
