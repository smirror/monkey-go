package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestTuplePatternSyntax(t *testing.T) {
	for _, tc := range []struct {
		source, rendering string
		count             int
	}{
		{"(x,)", "(x,)", 1},
		{"(x, _,)", "(x, _)", 2},
		{"((x,), Some(y), ())", "((x,), Some(y), ())", 3},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := parseLocatedProgram(t, "match x { "+tc.source+" => 42 }")
			pattern := p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatchExpression).Arms[0].Pattern
			if pattern.Kind != ast.TuplePattern {
				t.Fatal("not a tuple pattern")
			}
			if len(pattern.Elements) != tc.count {
				t.Fatal("incorrect pattern arity")
			}
			checkSpanText(t, pattern.Span(), tc.source)
			if pattern.String() != tc.rendering {
				t.Fatal(pattern.String())
			}
		})
	}
}

func TestInvalidTuplePatterns(t *testing.T) {
	for _, source := range []string{"(x)", "(x,,y)", "(x,y", "(x,y z)", "(x, x)", "(Some(x), (x,))"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New("match x { " + source + " => 42 }"))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("accepted invalid tuple pattern")
			}
		})
	}
}
