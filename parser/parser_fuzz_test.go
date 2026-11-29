package parser

import (
	"monkey-go/ast"
	"monkey-go/diagnostic"
	"monkey-go/lexer"
	"testing"
)

func FuzzParser(f *testing.F) {
	for _, input := range []string{
		"", "let x = 1; x + 2;", "let = 1;", "let x = ;", "return ;", "1 + ;",
		"for i in range(3) {", "if (true) { 10", "fn(x) { return x", "(",
		"[1,]", "f(,)", "if (;) {}", "\x00let x = 1", "\xff+1",
		"\"あ\n🙂", "// あ🙂\r\nlet x = @;", "{\"key\": [1, 2]}",
		"let twice = macro(x) { x + x; }; twice(3 + 1);",
		"for i in range(3) { if (i == 1) { continue; } break; }", "break; continue;",
	} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		// Bound nesting and diagnostic rendering work without excluding malformed syntax.
		if len(input) > 4096 {
			t.Skip()
		}
		p := New(lexer.NewWithFilename("errors.mk", input))
		program := p.ParseProgram()
		if program == nil {
			t.Fatal("parser returned a nil program")
		}
		checkSpanBounds(t, program.Span())
		checkDiagnosticSource(t, program.Span().Source, input)
		for _, statement := range program.Statements {
			if statement == nil {
				t.Fatal("parser retained a nil statement")
			}
			checkSpanBounds(t, statement.Span())
			if expression, ok := statement.(*ast.ExpressionStatement); ok && expression.Expression == nil {
				t.Fatal("parser retained a nil expression statement")
			}
		}
		diagnostics := p.Diagnostics()
		checkDiagnosticMessages(t, p.Errors(), diagnostics)
		for _, d := range diagnostics {
			checkSpanBounds(t, d.Span)
			checkDiagnosticSource(t, d.Span.Source, input)
			if d.Kind != diagnostic.Syntax || d.Message == "" {
				t.Fatalf("invalid syntax diagnostic: %+v", d)
			}
			if rendered := diagnostic.Format(d); rendered == "" {
				t.Fatal("syntax diagnostic rendered as empty output")
			}
		}
	})
}
