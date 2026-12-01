package ast_test

import (
	"monkey-go/ast"
	"monkey-go/token"
	"testing"
)

func TestGenericParameterCopy(t *testing.T) {
	program := parseModifyProgram(t, "fn[T](x: T) -> T { x }")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	copied := ast.Modify(program, func(n ast.Node) ast.Node {
		if typ, ok := n.(*ast.TypeExpression); ok && typ.Token.Literal == "T" {
			typ.Token.Literal = "U"
		}
		return n
	}).(*ast.Program)
	fn := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if fn.TypeParameters[0].String() != "U" || fn.Parameters[0].Annotation.String() != "U" ||
		fn.ReturnType.String() != "U" || original.TypeParameters[0].String() != "T" {
		t.Fatal("generic declaration or use was not copied independently")
	}
	ast.SetSpan(fn.TypeParameters[0], token.Span{})
	if original.TypeParameters[0].Span().Source == nil {
		t.Fatal("generic declaration span was shared")
	}
}
