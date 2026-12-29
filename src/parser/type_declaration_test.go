package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestIndependentTypeSyntax(t *testing.T) {
	program := parseLocatedProgram(t, `type Entry Tuple<i64, String>; type Scores Array<i64>; let alias = fn(x){x}; alias(42); type(42);`)
	decl := program.Statements[0].(*ast.TypeStatement)
	if decl.Name.Literal != "Entry" || decl.String() != "type Entry Tuple<i64, String>;" {
		t.Fatal(decl)
	}
	assertTypeSyntax(t, decl.Target, "Tuple<i64, String>", "Tuple<i64, String>")
	checkSpanText(t, decl.Span(), "type Entry Tuple<i64, String>;")
	if len(program.Statements) != 5 || program.Statements[1].String() != "type Scores Array<i64>;" {
		t.Fatal(program)
	}
}

func TestIndependentTypeMigration(t *testing.T) {
	for _, tc := range []struct{ source, message, site string }{
		{"alias Id = i64", "use the target type directly", "alias"},
		{"alias List<T> = Array<T>", "alias declarations were removed", "alias"},
		{"type Id = i64", "type Id Base", "="},
		{"type List<T> Array<T>", "generic independent types are not supported", "<"},
		{"type Id", "type", ""},
	} {
		p := New(lexer.New(tc.source))
		p.ParseProgram()
		if len(p.Diagnostics()) != 1 || !strings.Contains(p.Diagnostics()[0].Message, tc.message) {
			t.Errorf("%s: %v", tc.source, p.Errors())
			continue
		}
		if tc.site != "" {
			checkSpanText(t, p.Diagnostics()[0].Span, tc.site)
		}
	}
}
