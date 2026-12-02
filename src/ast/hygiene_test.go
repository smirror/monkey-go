package ast_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"testing"
)

func TestIdentifierSyntaxContextDistinguishesSymbols(t *testing.T) {
	first := &ast.Identifier{Value: "value", Context: ast.NewSyntaxContext()}
	second := &ast.Identifier{Value: "value", Context: ast.NewSyntaxContext()}
	plain := &ast.Identifier{Value: "value"}
	symbols := map[ast.Symbol]bool{first.Symbol(): true, second.Symbol(): true, plain.Symbol(): true}
	if len(symbols) != 3 {
		t.Fatal("independent syntax origins shared a binding name")
	}
	if first.String() != plain.String() {
		t.Fatal("internal syntax context changed the displayed source name")
	}
}

func TestASTCopiesPreserveSyntaxContextIdentity(t *testing.T) {
	t.Run("Modify", func(t *testing.T) {
		checkHygienicCopy(t, func(node ast.Node) ast.Node {
			return ast.Modify(node, func(current ast.Node) ast.Node { return current })
		})
	})
	t.Run("Rewrite", func(t *testing.T) {
		checkHygienicCopy(t, func(node ast.Node) ast.Node {
			return ast.Rewrite(node, func(current ast.Node) (ast.Node, bool) { return current, true })
		})
	})
}

func checkHygienicCopy(t *testing.T, copyTree ast.Modifier) {
	t.Helper()
	context := ast.NewSyntaxContext()
	name := &ast.Identifier{Value: "value", Context: context, ByName: true}
	source := &token.Source{Name: "definition.mk", Text: "value"}
	span := token.Span{Source: source}
	ast.SetSpan(name, span)
	function := &ast.FunctionLiteral{
		Parameters: []*ast.Identifier{name},
		Body: &ast.BlockStatement{Statements: []ast.Statement{
			&ast.ExpressionStatement{Expression: name},
		}},
	}
	caller := &ast.Identifier{Value: "argument", Context: ast.NewSyntaxContext()}
	expansion := &ast.MacroExpansion{
		Context: context,
		Body: &ast.BlockStatement{Statements: []ast.Statement{
			&ast.ExpressionStatement{Expression: function},
		}},
		Call: &ast.CallExpression{Function: caller},
	}
	copied := copyTree(expansion).(*ast.MacroExpansion)
	if copied.Context != context {
		t.Fatal("copy changed the identity of the expansion context")
	}
	clonedFunction := copied.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	clonedReference := clonedFunction.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	assertCopiedIdentifierContext(t, clonedFunction.Parameters[0], name)
	assertCopiedIdentifierContext(t, clonedReference, name)
	assertCopiedIdentifierContext(t, copied.Call.Function.(*ast.Identifier), caller)
}

func assertCopiedIdentifierContext(t *testing.T, copied, original *ast.Identifier) {
	t.Helper()
	if copied == original {
		t.Fatal("copy reused a mutable identifier")
	}
	if copied.Symbol() != original.Symbol() {
		t.Fatal("copy changed the identifier's syntax origin")
	}
	if copied.ByName != original.ByName {
		t.Fatal("copy changed the parameter evaluation strategy")
	}
	if copied.Span() != original.Span() {
		t.Fatal("copy changed the identifier's source location")
	}
}
