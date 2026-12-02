package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestTypeAliasRenderingAndCopy(t *testing.T) {
	p := parseModifyProgram(t, "type Entry = Tuple[i64, String];")
	decl := p.Statements[0].(*ast.TypeAliasStatement)
	if decl.TokenLiteral() != "type" {
		t.Fatal("missing type token")
	}
	if decl.String() != "type Entry = Tuple[i64, String];" {
		t.Fatal(decl.String())
	}
	copied := ast.Modify(p, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	if copied.Statements[0].(*ast.TypeAliasStatement).Target == decl.Target {
		t.Fatal("shared target syntax")
	}
}
