package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/lexer"
	"testing"
)

func FuzzParser(f *testing.F) {
	for _, input := range []string{
		`f"{1:04x} {f"{x}"}"`, `f"{if x { "}" } else { a[1:] }}"`, `f"{x + }"`, `f"{:}"`, `f"{{{a`, `f"{1 2}"`,
		"let value2: Array<Option<i64>>=[];", "let m:Matrix<i64>=[1;2]", "f<Matrix<i64>>([1;])", "let bad:[i64;2]=[]", "let a:HashMap<String,Array<Option<i64>>>={};", "let t:Tuple<i64>=(1,);", "fn(lazy x:Array<i64>)->Option<i64>{none()}", "f[x?](42)", "let broken:{i64:}={};", "fn(lazy x: fn(i64) -> String) -> Unit {}", "let x: i64 | = 1;", "1.25 + 2e-3", "1e+", "1e999", "1.2.3",
		"", "let x = 1; x + 2;", "let = 1;", "let x = ;", "return ;", "return +;", "()", "(())", "fn() { return }()", "1 + ;",
		"if let Some(v) = item { v } else { 0 }", "while let (true, x) = next() { break }", "if let Some( = {",
		"for i in range(3) {", "if (true) { 10", "fn(x) { return x", "(",
		"[1,]", "f(,)", "if (;) {}", "\x00let x = 1", "\xff+1",
		"\"あ\n🙂", "// あ🙂\r\nlet x = @;", "{\"key\": [1, 2]}",
		"let twice = macro(x) { x + x; }; twice(3 + 1);",
		"macro m(x) quote { fn(x) { x + unquote(x) } }", "let m = macro(x) quote {unquote((x,))}", "macro bad(x) quote {unquote(}",
		"fn identity<T>(x:T)->T{x}; identity<i64>(42)", "fn name<T:>() {}", "fn name() {",
		"macro(name: ident, value) { let name = value; name; }",
		"macro(name: expr) {}", "macro(name: ident, name) {}", "fn(name: ident) {}",
		"fn(lazy x, y) { x + y }(1, 2)", "fn(lazy x,) {}", "fn(lazy) { lazy }",
		"for i in range(3) { if (i == 1) { continue; } break; }", "break; continue;",
		"\"あ\\n\\\"🙂\\\\\"", "\"bad\\q\"\n42", "/* /* nested */", "/* ok */ 42",
	} {
		f.Add(input)
	}
	f.Fuzz(fuzzParser)
}

func fuzzParser(t *testing.T, input string) {
	// Bound nesting and diagnostic rendering work without excluding malformed syntax.
	if len(input) > 4096 {
		t.Skip()
	}
	p := New(lexer.NewWithFilename("errors.mk", input))
	checkFuzzProgram(t, p.ParseProgram(), input)
	diagnostics := p.Diagnostics()
	checkDiagnosticMessages(t, p.Errors(), diagnostics)
	for _, d := range diagnostics {
		checkFuzzSyntaxDiagnostic(t, d, input)
	}
}

func checkFuzzProgram(t *testing.T, program *ast.Program, input string) {
	t.Helper()
	if program == nil {
		t.Fatal("parser returned a nil program")
	}
	checkSpanBounds(t, program.Span())
	checkDiagnosticSource(t, program.Span().Source, input)
	for _, statement := range program.Statements {
		checkFuzzStatement(t, statement)
	}
}

func checkFuzzStatement(t *testing.T, statement ast.Statement) {
	t.Helper()
	if statement == nil {
		t.Fatal("parser retained a nil statement")
	}
	checkSpanBounds(t, statement.Span())
	if expression, ok := statement.(*ast.ExpressionStatement); ok && expression.Expression == nil {
		t.Fatal("parser retained a nil expression statement")
	}
}

func checkFuzzSyntaxDiagnostic(t *testing.T, d Diagnostic, input string) {
	t.Helper()
	checkSpanBounds(t, d.Span)
	checkDiagnosticSource(t, d.Span.Source, input)
	if d.Kind != diagnostic.Syntax {
		t.Fatalf("invalid syntax diagnostic kind: %+v", d)
	}
	if d.Message == "" {
		t.Fatalf("syntax diagnostic has no message: %+v", d)
	}
	if rendered := diagnostic.Format(d); rendered == "" {
		t.Fatal("syntax diagnostic rendered as empty output")
	}
}
