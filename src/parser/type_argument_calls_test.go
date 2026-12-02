package parser

import (
	"monkey-go/src/ast"
	"testing"
)

func TestBracketCallCandidates(t *testing.T) {
	for _, tc := range []struct {
		source string
		args   int
		value  bool
	}{
		{"f[i64](1)", 1, true},
		{"f[Array[i64]]([])", 1, true},
		{"f[HashMap[String,i64]]({})", 1, false},
		{"f[i64,String](1,\"x\")", 2, false},
		{"f[i64 | None](1)", 1, false},
		{"f[fn(i64)->i64](1)", 1, false},
		{"f[(i64)](1)", 1, true},
		{"a[i + 1](2)", 0, true},
		{"a[0](2)", 0, true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			index := call.Function.(*ast.IndexExpression)
			if len(index.TypeArguments) != tc.args || (index.Index != nil) != tc.value {
				t.Fatalf("unexpected alternatives: %#v", index)
			}
			if tc.args != 0 && index.TypeArguments[0].Span().Source == nil {
				t.Fatal("missing type argument location")
			}
		})
	}
	program := parseLocatedProgram(t, "a[i]")
	index := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IndexExpression)
	if len(index.TypeArguments) != 0 || index.Index == nil {
		t.Fatal("ordinary index acquired type arguments")
	}
}
