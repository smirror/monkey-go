package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestMatchSyntaxAndLocations(t *testing.T) {
	source := "match some(none()) { Some(Some(x)) => x, Some(None) => { 0 }, None => -1, _ => 2, }"
	program := parseLocatedProgram(t, source)
	m := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	if len(m.Arms) != 4 {
		t.Fatal("incorrect match arm count")
	}
	if m.Arms[0].Pattern.Kind != ast.SomePattern {
		t.Fatal("missing outer Some")
	}
	if len(m.Arms[0].Pattern.Binders()) != 1 {
		t.Fatal("missing nested binder")
	}
	checkSpanText(t, m.Arms[0].Pattern.Span(), "Some(Some(x))")
	checkSpanText(t, m.Arms[1].Pattern.Span(), "Some(None)")
	checkSpanText(t, m.Arms[2].Pattern.Span(), "None")
	checkSpanText(t, m.Span(), source)
}

func TestConditionalPatternLocations(t *testing.T) {
	source := "if let Some(x) = item { x }"
	program := parseLocatedProgram(t, source)
	m := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression)
	checkSpanText(t, m.Span(), source)
	checkSpanText(t, m.Arms[0].Pattern.Span(), "Some(x)")
	checkSpanText(t, m.Arms[0].Body.Statements[1].Span(), "}")
	checkSpanText(t, m.Arms[1].Body.Span(), "}")
	loop := parseLocatedProgram(t, "while let (true, n) = step() { break }").Statements[0].(*ast.WhileStatement)
	checkSpanText(t, loop.Pattern.Span(), "(true, n)")
	checkSpanText(t, loop.Condition.Span(), "step()")
}

func TestMalformedMatch(t *testing.T) {
	for _, source := range []string{
		"if let Some( = x {}", "while let Some(x) == item {}", "if let Some(x) = {}",
		"if let (x,x) = item {}", "while let _ = next() {}", "if let v = item {}",
		"if let Some(x) = item if x > 0 {}", "while let [x] = xs {}", "if let 0 | 1 = n {}",
		"match 1 {}", "match 1 { _ 1 }", "match 1 { Some() => 1 }",
		"match 1 { None => }", "match 1 { Some(x,y) => 1 }",
		"match 1 { 1 + 2 => 1 }", "match 1 { _ => 1 _ => 2 }",
		"match 1", "match {", "match 1 { Some => 1 }", "match 1 { Some(x => 1 }",
		"match 1 { _ => 1,",
	} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatalf("accepted malformed match: %s", source)
			}
		})
	}
}

func TestPatternConstructorHints(t *testing.T) {
	for _, tc := range []struct{ src, hint string }{
		{"match v { some(x) => x }", "Some"},
		{"if let ok(v) = r { v }", "Ok"},
		{"while let err(e) = r { break }", "Err"},
		{"match v { none() => 0 }", "None"},
		{"match v { None() => 0 }", "None"},
		{"if let none = v { 1 }", "None"},
	} {
		p := New(lexer.New(tc.src))
		p.ParseProgram()
		if len(p.Errors()) != 1 || !strings.Contains(p.Errors()[0], "'"+tc.hint+"'") {
			t.Errorf("%s: %v", tc.src, p.Errors())
		}
	}
}
