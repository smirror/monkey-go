package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"strings"
	"testing"
)

// Simulate legal syntax moved across execution boundaries by an AST rewrite.
func TestDeferBoundariesAfterRewrite(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"return ();", "return"},
		{"x?;", "failure propagation"},
		{"break;", "loop control"},
		{"continue;", "loop control"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			a := accepted(t, "fn outer(x) { while true { defer {}; "+tc.source+" } }", nil)
			loop := functionAt(a, 0).Body.Statements[0].(*ast.WhileStatement)
			registration := loop.Body.Statements[0].(*ast.ExpressionStatement)
			body := registration.Expression.(*ast.CallExpression).Function.(*ast.FunctionLiteral).Body
			body.Statements = loop.Body.Statements[1:]
			loop.Body.Statements = loop.Body.Statements[:1]
			result := semantic.Resolve(a.Program, nil)
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic: %+v", result.Diagnostics)
			}
			d := result.Diagnostics[0]
			if !strings.Contains(d.Message, tc.message) || d.Span.Start != body.Statements[0].Span().Start {
				t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
			}
		})
	}
}

func TestDeferRegistrationAfterRewrite(t *testing.T) {
	a := accepted(t, "fn f() { defer {}; () }", nil)
	body := functionAt(a, 0).Body
	stmt := body.Statements[0].(*ast.ExpressionStatement)
	top := semantic.Resolve(&ast.Program{Statements: []ast.Statement{stmt}}, nil)
	if len(top.Diagnostics) != 1 || !strings.Contains(top.Diagnostics[0].Message, "function body") {
		t.Fatal(top.Diagnostics)
	}
	stmt.Expression = body.Statements[1].(*ast.ExpressionStatement).Expression
	invalid := semantic.Resolve(a.Program, nil)
	if len(invalid.Diagnostics) != 1 || !strings.Contains(invalid.Diagnostics[0].Message, "call or block") {
		t.Fatal(invalid.Diagnostics)
	}
}
