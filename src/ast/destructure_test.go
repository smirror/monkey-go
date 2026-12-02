package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestDestructureCopyAndRendering(t *testing.T) {
	source := "let mut (x, (_, y)): Tuple[i64, Tuple[Bool, String]] = (1, (true, \"text\"));"
	program := parseModifyProgram(t, source)
	stmt := program.Statements[0].(*ast.DestructureStatement)
	if stmt.TokenLiteral() != "let" {
		t.Fatal("missing declaration token")
	}
	if stmt.String() != "let mut (x, (_, y)): Tuple[i64, Tuple[Bool, String]] = (1, (true, text));" {
		t.Fatal(stmt.String())
	}
	stmt.ResolvedBindings = map[ast.Symbol]uint64{stmt.Pattern.Binders()[0].Symbol(): 42}
	copied := ast.Modify(program, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	next := copied.Statements[0].(*ast.DestructureStatement)
	if next.Pattern == stmt.Pattern {
		t.Fatal("shared pattern")
	}
	if next.Annotation == stmt.Annotation {
		t.Fatal("shared annotation")
	}
	if next.Value == stmt.Value {
		t.Fatal("shared initializer")
	}
	symbol := stmt.Pattern.Binders()[0].Symbol()
	next.ResolvedBindings[symbol] = 1
	if stmt.ResolvedBindings[symbol] != 42 {
		t.Fatal("shared binding ID map")
	}
}
