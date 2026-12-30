package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestStructAndRecordSyntax(t *testing.T) {
	p := parseLocatedProgram(t, "struct Point { x: f64, y: i64, }; let p=Point {y:2,x:1,}; p.x")
	decl := p.Statements[0].(*ast.StructStatement)
	if decl.Name.Literal != "Point" {
		t.Fatal("missing struct name")
	}
	if len(decl.Fields) != 2 {
		t.Fatal("missing fields")
	}
	assertTypeSyntax(t, decl.Fields[0].Type, "f64", "f64")
	value := p.Statements[1].(*ast.LetStatement).Value.(*ast.RecordLiteral)
	checkSpanText(t, value.Span(), "Point {y:2,x:1,}")
	if value.Fields[0].Name.Literal != "y" {
		t.Fatal("initializer order changed")
	}
	access := p.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.FieldExpression)
	checkSpanText(t, access.Span(), "p.x")
}

func TestMalformedRecordSyntax(t *testing.T) {
	for _, source := range []string{
		"struct P", "struct P { x i64 }", "struct P { x: }", "struct P { x:i64 y:i64 }",
		"P { 1:2 }", "P { x 1 }", "P { x: }", "P { x:1 y:2 }", "p.",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted malformed record syntax")
			}
		})
	}
}

func TestRecordKeywordsRemainContextual(t *testing.T) {
	p := parseLocatedProgram(t, "let new=1; let struct=2; new+struct")
	if len(p.Statements) != 3 {
		t.Fatal("contextual names broke ordinary let")
	}
}

func TestRemovedRecordPrefixRejected(t *testing.T) {
	for _, source := range []string{
		"new P{x:42}", "new lib.P{x:42}", "new Box<i64>{value:42}",
		"let p=new P{x:42}", "match new P{x:42} { _=>0 }", "new P",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			diagnostics := p.Diagnostics()
			if len(diagnostics) == 0 || diagnostics[0].Message != "record construction no longer uses new; write Type { fields }" {
				t.Fatalf("missing migration diagnostic: %+v", diagnostics)
			}
		})
	}
}
