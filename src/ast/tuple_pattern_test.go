package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestWhileLetCopy(t *testing.T) {
	program := parseModifyProgram(t, "while let Some(v) = item { v }")
	loop := program.Statements[0].(*ast.WhileStatement)
	copy := ast.Modify(loop, func(n ast.Node) ast.Node { return n }).(*ast.WhileStatement)
	if copy.Pattern.Payload.Name == loop.Pattern.Payload.Name {
		t.Fatal("copied loop shares binder")
	}
	if copy.String() != "while let Some(v) = item {v}" {
		t.Fatal(copy.String())
	}
}

func TestTuplePatternCopyAndBinders(t *testing.T) {
	program := parseModifyProgram(t, "match t { ((x,), Some(y), _) => x }")
	p := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression).Arms[0].Pattern
	copied := ast.Modify(program, func(n ast.Node) ast.Node { return n }).(*ast.Program)
	q := copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression).Arms[0].Pattern
	if p.String() != "((x,), Some(y), _)" {
		t.Fatal(p.String())
	}
	if q.String() != p.String() {
		t.Fatal("copy changed pattern")
	}
	binders := q.Binders()
	if len(binders) != 2 {
		t.Fatal("missing binders")
	}
	for i, binder := range p.Binders() {
		if binder == binders[i] {
			t.Fatal("binder shared by copy")
		}
	}
}

func TestDuplicateNestedPatternBinder(t *testing.T) {
	p := &ast.Pattern{Kind: ast.TuplePattern, Elements: []*ast.Pattern{
		{Kind: ast.BindingPattern, Name: &ast.Identifier{Value: "x"}},
		{Kind: ast.SomePattern, Payload: &ast.Pattern{Kind: ast.BindingPattern, Name: &ast.Identifier{Value: "x"}}},
	}}
	if p.DuplicateBinder() != p.Elements[1].Payload.Name {
		t.Fatal("duplicate binder not detected")
	}
}
