package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestLiteralPatternDisplayAndCopy(t *testing.T) {
	program := parseModifyProgram(t, "match x { \"a\\n\" => 1, -2 => 2, _ => 0 }")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if got := original.Arms[0].Pattern.String(); got != "\"a\\n\"" {
		t.Fatal(got)
	}
	copied := ast.Modify(program, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	pattern := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression).Arms[0].Pattern
	if pattern.Literal == original.Arms[0].Pattern.Literal {
		t.Fatal("literal syntax was not copied")
	}
	if got := copied.String(); got != program.String() {
		t.Fatal(got)
	}
}
