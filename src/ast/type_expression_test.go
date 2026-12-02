package ast_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"testing"
)

func TestTypeAnnotationRewriteAndCopy(t *testing.T) {
	source := "let f: fn(lazy i64)->Array[i64] = fn(lazy x: i64) -> Array[i64] { [x] }"
	program := parseModifyProgram(t, source)
	before := program.String()
	copied := ast.Modify(program, func(n ast.Node) ast.Node {
		if typ, ok := n.(*ast.TypeExpression); ok && typ.Token.Literal == "i64" {
			typ.Token.Literal = "f64"
		}
		return n
	}).(*ast.Program)
	if program.String() != before {
		t.Fatal("rewrite changed original annotations")
	}
	binding := copied.Statements[0].(*ast.LetStatement)
	if binding.Name.Annotation.String() != "fn(lazy f64) -> Array[f64]" {
		t.Fatal(binding.Name.Annotation.String())
	}
	fn := binding.Value.(*ast.FunctionLiteral)
	if fn.Parameters[0].Annotation.String() != "f64" || fn.ReturnType.String() != "Array[f64]" {
		t.Fatal("function annotation not visited")
	}
	original := program.Statements[0].(*ast.LetStatement).Name.Annotation
	ast.SetSpan(binding.Name.Annotation, token.Span{})
	if original.Span().Source == nil {
		t.Fatal("annotation span shared with copy")
	}
}
