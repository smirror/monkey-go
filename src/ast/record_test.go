package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestBuiltinConstructorQualifiers(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Iterator.unfold", "Iterator.unfold"},
		{"Iterator<i64>.unfold", "Iterator.unfold"},
		{"Box.unfold", ""},
		{"Option.Some", "some"},
	} {
		p := parseModifyProgram(t, tc.source)
		field := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FieldExpression)
		if got := ast.BuiltinConstructor(field); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.source, got, tc.want)
		}
	}
}

func TestRecordSyntaxCopyAndRendering(t *testing.T) {
	p := parseModifyProgram(t, "struct Point {x: i64}; Point {x: 42}.x")
	copied := ast.Modify(p, func(node ast.Node) ast.Node { return node }).(*ast.Program)
	decl := p.Statements[0].(*ast.StructStatement)
	other := copied.Statements[0].(*ast.StructStatement)
	if decl.String() != "struct Point {x: i64}" || decl.TokenLiteral() != "struct" {
		t.Fatal(decl.String())
	}
	if decl.Fields[0].Type == other.Fields[0].Type {
		t.Fatal("shared field annotation")
	}
	assertRecordCopy(t, p, copied)
}

func assertRecordCopy(t *testing.T, original, copied *ast.Program) {
	t.Helper()
	a := original.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.FieldExpression)
	b := copied.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.FieldExpression)
	if a.String() != "(Point {x: 42}.x)" || a.TokenLiteral() != "." {
		t.Fatal(a.String())
	}
	x, y := a.Left.(*ast.RecordLiteral), b.Left.(*ast.RecordLiteral)
	if x.TokenLiteral() != "Point" {
		t.Fatal("missing record token")
	}
	if x.Type == y.Type || x.Fields[0].Value == y.Fields[0].Value {
		t.Fatal("shared record child")
	}
}

func TestNaturalShapeSyntaxCopy(t *testing.T) {
	const source = `struct Batch<const N> {data: Matrix<i64> shape(N, 1), scalar: Tensor<i64, 0> shape()}`
	decl := parseModifyProgram(t, source).Statements[0].(*ast.StructStatement)
	copied := ast.Modify(decl, func(node ast.Node) ast.Node { return node }).(*ast.StructStatement)
	copied.Fields[0].Shape[0].Token.Literal = "M"
	if decl.String() != source || copied.Fields[1].Shape == nil {
		t.Fatal("shared axis syntax or lost rank-zero constraint", decl, copied)
	}
}
