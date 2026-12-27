package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestTypeRenderingAndCopy(t *testing.T) {
	p := parseModifyProgram(t, "type Entry Tuple<i64, String>;")
	decl := p.Statements[0].(*ast.TypeStatement)
	if decl.TokenLiteral() != "type" {
		t.Fatal("missing type token")
	}
	if decl.String() != "type Entry Tuple<i64, String>;" {
		t.Fatal(decl.String())
	}
	copied := ast.Modify(p, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	if copied.Statements[0].(*ast.TypeStatement).Target == decl.Target {
		t.Fatal("shared target syntax")
	}
}


func TestTypeStatementTokenAndEmptyTypeCopy(t *testing.T) {
	stmt := &ast.TypeStatement{}
	copied := ast.Modify(stmt, func(node ast.Node) ast.Node { return node }).(*ast.TypeStatement)
	if copied == stmt {
		t.Fatal("type statement was not copied")
	}
	if copied.Target != nil {
		t.Fatal("copy invented a type")
	}
	if got := copied.TokenLiteral(); got != "" {
		t.Fatal(got)
	}
}
