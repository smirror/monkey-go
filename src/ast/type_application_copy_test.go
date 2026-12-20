package ast_test

import (
	"monkey-go/src/ast"
	"strings"
	"testing"
)

func TestTypeOnlyBracketCopiesAndDisplays(t *testing.T) {
	program := parseModifyProgram(t, "f[fn(i64)->i64,String](1)")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Function.(*ast.IndexExpression)
	if !strings.Contains(original.String(), "String") {
		t.Fatal(original.String())
	}
	copied := ast.Modify(program, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	index := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Function.(*ast.IndexExpression)
	if index.TypeArguments[0] == original.TypeArguments[0] {
		t.Fatal("type argument syntax was not copied")
	}
	if index.Index != nil {
		t.Fatal("type-only application acquired a value index")
	}
}

func TestAmbiguousBracketCopiesBothAlternatives(t *testing.T) {
	program := parseModifyProgram(t, "f[i64](1)")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Function.(*ast.IndexExpression)
	copied := ast.Modify(program, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	index := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Function.(*ast.IndexExpression)
	if index.TypeArguments[0] == original.TypeArguments[0] {
		t.Fatal("type alternative was not copied")
	}
	if index.Index == original.Index {
		t.Fatal("value alternative was not copied")
	}
}
