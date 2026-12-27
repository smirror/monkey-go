package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestImplRenderingAndCopy(t *testing.T) {
	for _, source := range []string{
		"impl Box { const LIMIT = 42; fn make() { 42 } get(self) { 42 } }",
		"impl Box<i64> { fn get(self) { 42 } }",
		"impl<U: Reader> Box<U> { fn get(self) { 42 } }",
		"impl<U: Reader> Box<U>: Reader { fn read(self) { 42 } }",
	} {
		decl := parseModifyProgram(t, source).Statements[0].(*ast.ImplStatement)
		clone := ast.Modify(decl, func(n ast.Node) ast.Node { return n }).(*ast.ImplStatement)
		if clone.TokenLiteral() != "impl" || clone.Receiver == decl.Receiver {
			t.Fatalf("invalid receiver copy for %s", source)
		}
		if got := clone.String(); got != decl.String() {
			t.Fatalf("impl changed when copied: %s -> %s", decl, got)
		}
		if got := parseModifyProgram(t, clone.String()).String(); got != decl.String() {
			t.Fatalf("impl changed when reparsed: %s -> %s", decl, got)
		}
	}
}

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
