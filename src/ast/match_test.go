package ast_test

import (
	"monkey-go/src/ast"
	"strings"
	"testing"
)

func TestMatchPatternCopyAndDisplay(t *testing.T) {
	program := parseModifyProgram(t, "match some(none()) { Some(Some(x)) => x, Some(None) => 0, None => -1, _ => 2 }")
	original := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if original.TokenLiteral() != "match" {
		t.Fatal("incorrect match token")
	}
	assertMatchDisplay(t, original)
	copyProgram := ast.Modify(program, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	copied := copyProgram.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if copied == original {
		t.Fatal("match syntax was not copied")
	}
	if copied.Arms[0].Pattern.Binders()[0] == original.Arms[0].Pattern.Binders()[0] {
		t.Fatal("nested pattern binder was not copied")
	}
	if copied.Arms[0].Body == original.Arms[0].Body {
		t.Fatal("match arm body was not copied")
	}
	if copied.String() != original.String() {
		t.Fatal("copy changed match syntax")
	}
}

func assertMatchDisplay(t *testing.T, m *ast.MatchExpression) {
	t.Helper()
	for _, want := range []string{"Some(Some(x))", "Some(None)", "None =>", "_ =>"} {
		if !strings.Contains(m.String(), want) {
			t.Fatalf("missing %q from %s", want, m.String())
		}
	}
	if m.Arms[0].Pattern.TokenLiteral() != "Some" {
		t.Fatal("tag token lost")
	}
	if len(m.Arms[1].Pattern.Binders()) != 0 {
		t.Fatal("None introduced a binder")
	}
}
