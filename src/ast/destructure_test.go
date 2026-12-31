package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestDestructureCopyAndRendering(t *testing.T) {
	source := "let mut (x, (_, y)): Tuple<i64, Tuple<Bool, String>> = (1, (true, \"text\"));"
	program := parseModifyProgram(t, source)
	stmt := program.Statements[0].(*ast.DestructureStatement)
	if stmt.TokenLiteral() != "let" {
		t.Fatal("missing declaration token")
	}
	if stmt.String() != "let mut (x, (_, y)): Tuple<i64, Tuple<Bool, String>> = (1, (true, text));" {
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

func TestDestructurePatternAdmissibility(t *testing.T) {
	for _, tc := range []struct {
		name    string
		pattern *ast.Pattern
		want    bool
	}{
		{"binder", &ast.Pattern{Kind: ast.BindingPattern}, true},
		{"wildcard", &ast.Pattern{Kind: ast.WildcardPattern}, true},
		{"unit", &ast.Pattern{Kind: ast.LiteralPattern, Literal: &ast.UnitLiteral{}}, true},
		{"number", &ast.Pattern{Kind: ast.LiteralPattern, Literal: &ast.IntegerLiteral{}}, false},
		{"tag", &ast.Pattern{Kind: ast.SomePattern}, false},
		{"nested", &ast.Pattern{Kind: ast.TuplePattern, Elements: []*ast.Pattern{{Kind: ast.BindingPattern}}}, true},
		{"nested refutable", &ast.Pattern{Kind: ast.TuplePattern, Elements: []*ast.Pattern{{Kind: ast.NonePattern}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.pattern.IsDestructure(); got != tc.want {
				t.Fatalf("admissible = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestImmutableDestructureRendering(t *testing.T) {
	stmt := parseModifyProgram(t, "let (x,) = (1,);").Statements[0]
	if got := stmt.String(); got != "let (x,) = (1,);" {
		t.Fatal(got)
	}
}
