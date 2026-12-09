package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestTypeAliasRenderingAndCopy(t *testing.T) {
	p := parseModifyProgram(t, "alias Entry = Tuple[i64, String];")
	decl := p.Statements[0].(*ast.TypeAliasStatement)
	if decl.TokenLiteral() != "alias" {
		t.Fatal("missing type token")
	}
	if decl.String() != "alias Entry = Tuple[i64, String];" {
		t.Fatal(decl.String())
	}
	copied := ast.Modify(p, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	if copied.Statements[0].(*ast.TypeAliasStatement).Target == decl.Target {
		t.Fatal("shared target syntax")
	}
}


func TestAliasStatementTokenAndEmptyTypeCopy(t *testing.T) {
	stmt := &ast.TypeAliasStatement{}
	copied := ast.Modify(stmt, func(node ast.Node) ast.Node { return node }).(*ast.TypeAliasStatement)
	if copied == stmt {
		t.Fatal("alias statement was not copied")
	}
	if copied.Target != nil {
		t.Fatal("copy invented a type")
	}
	if got := copied.TokenLiteral(); got != "" {
		t.Fatal(got)
	}
}
