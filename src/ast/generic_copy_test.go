package ast_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"testing"
)

func TestGenericParameterCopy(t *testing.T) {
	program := parseModifyProgram(t, "fn[T](x: T) -> T { x }")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	copied := ast.Modify(program, func(n ast.Node) ast.Node {
		if typ, ok := n.(*ast.TypeExpression); ok {
			typ.Token.Literal = "U"
		}
		return n
	}).(*ast.Program)
	fn := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	for _, node := range []*ast.TypeExpression{fn.TypeParameters[0], fn.Parameters[0].Annotation, fn.ReturnType} {
		if node.String() != "U" {
			t.Fatal("generic type syntax was not copied")
		}
	}
	if original.TypeParameters[0].String() != "T" {
		t.Fatal("original generic declaration was mutated")
	}
	ast.SetSpan(fn.TypeParameters[0], token.Span{})
	if original.TypeParameters[0].Span().Source == nil {
		t.Fatal("generic declaration span was shared")
	}
}
