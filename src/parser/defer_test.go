package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestDeferSyntaxAndLocations(t *testing.T) {
	program := parseLocatedProgram(t, `fn f() {
		defer out.write<i64>(x);
		defer /* later */ { close() };
		defer (fn() { close() })();
	}`)
	copy := ast.Modify(program, func(n ast.Node) ast.Node { return n })
	rewritten := ast.Rewrite(copy, func(n ast.Node) (ast.Node, bool) { return n, true })
	body := rewritten.(*ast.Program).Statements[0].(*ast.LetStatement).Value.(*ast.FunctionLiteral).Body
	registration := func(i int, want string) *ast.ExpressionStatement {
		t.Helper()
		stmt := body.Statements[i].(*ast.ExpressionStatement)
		if !stmt.Deferred || stmt.TokenLiteral() != "defer" {
			t.Fatalf("not a registration: %v", stmt)
		}
		call := stmt.Expression.(*ast.CallExpression)
		checkSpanText(t, call.Span(), want)
		checkSpanText(t, stmt.Token.Span, "defer")
		return stmt
	}
	method := registration(0, "out.write<i64>(x)")
	if method.String() != "defer "+method.Expression.String() {
		t.Fatalf("rendered %q", method.String())
	}
	const block = "{ close() }"
	checkDeferredBlock(t, registration(1, block), block)
	explicit := registration(2, "(fn() { close() })()")
	if explicit.Expression.(*ast.CallExpression).Function.(*ast.FunctionLiteral).DeferBody {
		t.Fatal("explicit closure marked synthetic")
	}
}

func checkDeferredBlock(t *testing.T, stmt *ast.ExpressionStatement, want string) {
	t.Helper()
	checkSpanText(t, stmt.Span(), "defer /* later */ { close() };")
	call := stmt.Expression.(*ast.CallExpression)
	fn := call.Function.(*ast.FunctionLiteral)
	checkSpanText(t, fn.Span(), want)
	checkSpanText(t, fn.Body.Span(), want)
	if !fn.DeferBody || stmt.String() != "defer "+want {
		t.Fatalf("wrong synthetic closure: %v", stmt)
	}
	if len(fn.Parameters) != 0 || len(call.Arguments) != 0 {
		t.Fatalf("expected a zero-argument closure call: %v", call)
	}
}

func TestDeferRemainsAnIdentifier(t *testing.T) {
	program := parseLocatedProgram(t, `fn defer(x) { x }
		fn g() { let mut defer = f; defer = g; defer(1); defer (1); defer(fn() {})(); defer.x(); defer<i64>(1); defer[0]; defer }`)
	ast.Rewrite(program, func(n ast.Node) (ast.Node, bool) {
		if stmt, ok := n.(*ast.ExpressionStatement); ok && stmt.Deferred {
			t.Fatalf("identifier parsed as defer statement: %v", stmt)
		}
		return n, true
	})
}

func TestDeferControlBoundaries(t *testing.T) {
	parseLocatedProgram(t, `fn f() { outer: while true {
		defer {
			inner: while true { if flag { continue inner } break }
			fn nested() { return get()? }
			defer close();
		}
		defer close(get()?);
		continue outer
	} return }`)
	for _, tc := range []struct{ source, at string }{
		{"defer f()", "defer"},
		{"if true { defer {} }", "defer"},
		{"fn f() { defer cleanup }", "cleanup"},
		{"fn f() { defer cleanup()? }", "?"},
		{"fn f() { defer x = 1 }", "="},
		{"fn f() { defer return }", "return"},
		{"fn f() { defer { if true { return } } }", "return"},
		{"fn f() { defer { fn g() {} get()? } }", "?"},
		{"fn f() { while true { defer { break } } }", "break"},
		{"fn f() { while true { defer { continue } } }", "continue"},
		{"fn f() { outer: while true { defer { while true { break outer } } } }", "outer"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := New(lexer.New(tc.source))
			p.ParseProgram()
			if len(p.Diagnostics()) == 0 {
				t.Fatal("expected diagnostic")
			}
			checkSpanText(t, p.Diagnostics()[0].Span, tc.at)
		})
	}
}
