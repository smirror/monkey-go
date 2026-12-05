package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestEnumSyntaxAndQualifiedPatterns(t *testing.T) {
	source := "enum Event { Idle, Move(i64, i64), Text(String), };"
	program := parseLocatedProgram(t, source)
	decl := program.Statements[0].(*ast.EnumStatement)
	if decl.Name.Literal != "Event" || len(decl.Variants)!=3 || len(decl.Variants[1].Payload)!=2 {
		t.Fatal("enum declaration lost variants")
	}
	checkSpanText(t, decl.Span(), source)
	if got:=decl.String();got!="enum Event {Idle, Move(i64, i64), Text(String)}" {
		t.Fatal(got)
	}
	source = "Event::Move(1, 2)"
	program = parseLocatedProgram(t,source)
	literal := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.EnumLiteral)
	if literal.Type.String()!="Event" || literal.Variant.Literal!="Move" || len(literal.Elements)!=2 || literal.String()!=source {
		t.Fatal("qualified construction lost payload")
	}
	checkSpanText(t,literal.Span(),source)
	source="match x { Event::Move(Some(a), (b,c)) => a, Event::Idle => 0 }"
	program=parseLocatedProgram(t,source)
	match:=program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	pattern:=match.Arms[0].Pattern
	if pattern.Kind!=ast.EnumPattern || pattern.EnumType.String()!="Event" || len(pattern.Binders())!=3 || pattern.String()!="Event::Move(Some(a), (b, c))" {
		t.Fatal("qualified pattern lost its nested binders")
	}
}

func TestEnumSyntaxRejections(t *testing.T) {
	for _,source:=range []string{
		"enum E {}", "enum E { A(i64, }", "enum E { A B }", "enum E { A(", "enum E[T] { A(T) }",
		"E::", "E::42", "E::A(,)", "E::A(1,", "match x { E::A(a,a) => a }",
		"match x { E::A( => 1 }",
	} {
		p:=New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors())==0 {t.Fatalf("accepted %q",source)}
	}
}
