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
	if decl.Name.Literal != "Event" || len(decl.Variants) != 3 || len(decl.Variants[1].Payload) != 2 {
		t.Fatal("enum declaration lost variants")
	}
	checkSpanText(t, decl.Span(), source)
	if got := decl.String(); got != "enum Event {Idle, Move(i64, i64), Text(String)}" {
		t.Fatal(got)
	}
	source = "Event.Move(1, 2)"
	program = parseLocatedProgram(t, source)
	call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	field := call.Function.(*ast.FieldExpression)
	if field.Left.(*ast.Identifier).Value != "Event" || field.Name.Literal != "Move" || len(call.Arguments) != 2 {
		t.Fatal("construction must share ordinary member/call syntax")
	}
	checkSpanText(t, call.Span(), source)
	program = parseLocatedProgram(t, "Event.Idle")
	if _, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FieldExpression); !ok {
		t.Fatal("nullary construction must share ordinary field syntax")
	}
	source = "match x { Event.Move(Some(a), (b,c)) => a, Event.Idle => 0 }"
	program = parseLocatedProgram(t, source)
	match := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	pattern := match.Arms[0].Pattern
	if pattern.Kind != ast.EnumPattern || pattern.EnumType.String() != "Event" || len(pattern.Binders()) != 3 || pattern.String() != "Event.Move(Some(a), (b, c))" {
		t.Fatal("qualified pattern lost its nested binders")
	}
}

func TestEnumSyntaxRejections(t *testing.T) {
	for _, source := range []string{
		"enum E {}", "enum E { A(i64, }", "enum E { A B }", "enum E { A(", "enum E<> { A }",
		"E.", "E::A", "E::A(1)", "match x { E::A => 0 }",
		"E.A(,)", "E.A(1,", "match x { E.A(a,a) => a }",
		"match x { E.A( => 1 }",
	} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}
