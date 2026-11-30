package parser

import (
	"monkey-go/ast"
	"monkey-go/lexer"
	"strings"
	"testing"
)

func TestMacroIdentifierParameters(t *testing.T) {
	tests := []struct {
		parameters string
		names      []string
		ident      []bool
	}{
		{"name: ident, value", []string{"name", "value"}, []bool{true, false}},
		{"value, name: ident", []string{"value", "name"}, []bool{false, true}},
		{"ident: ident, lazy: ident", []string{"ident", "lazy"}, []bool{true, true}},
		{"ident, lazy", []string{"ident", "lazy"}, []bool{false, false}},
	}
	for _, tt := range tests {
		t.Run(tt.parameters, func(t *testing.T) {
			literal := parseMacroDeclaration(t, "let expose = macro("+tt.parameters+") {};")
			if len(literal.Parameters) != len(tt.names) {
				t.Fatalf("parameter count = %d, want %d", len(literal.Parameters), len(tt.names))
			}
			for i, parameter := range literal.Parameters {
				checkMacroParameter(t, parameter, tt.names[i], tt.ident[i])
			}
		})
	}
}

func checkMacroParameter(t *testing.T, parameter *ast.Identifier, name string, ident bool) {
	t.Helper()
	testIdentifier(t, parameter, name)
	if parameter.IdentifierParameter != ident {
		t.Errorf("%s identifier parameter = %t, want %t", name, parameter.IdentifierParameter, ident)
	}
	if parameter.ByName {
		t.Errorf("macro parameter %s has the function-only lazy modifier", name)
	}
	checkSpanText(t, parameter.Span(), name)
}

func TestIdentifierParameterAnnotationStaysOnDeclaration(t *testing.T) {
	literal := parseMacroDeclaration(t, "let expose = macro(name: ident, value) { let name = value; name; };")
	binding := literal.Body.Statements[0].(*ast.LetStatement)
	reference := literal.Body.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	for _, node := range []*ast.Identifier{binding.Name, reference} {
		if node.IdentifierParameter || node.ByName {
			t.Fatalf("body identifier contains parameter metadata: %+v", node)
		}
	}
}

func TestIdentifierParameterAnnotationIsContextual(t *testing.T) {
	for _, input := range []string{
		"let ident = 1; ident;",
		"let ident = \"key\"; {ident: 1};",
		"fn(ident) { ident }",
		"fn(lazy ident) { ident }",
		"macro(ident) { ident }",
		"macro(lazy: ident) { lazy }",
		// Duplicate function parameters retain their existing parser behavior.
		"fn(value, value) { value }",
	} {
		t.Run(input, func(t *testing.T) {
			p := New(lexer.New(input))
			p.ParseProgram()
			checkParserErrors(t, p)
		})
	}
}

func TestIdentifierParameterDiagnostics(t *testing.T) {
	tests := []struct {
		input   string
		message string
		token   string
	}{
		{"macro(: ident) {}", "expected next token to be IDENT, got : instead.", ":"},
		{"macro(name:) {}", "expected next token to be IDENT, got ) instead.", ")"},
		{"macro(name: 1) {}", "expected next token to be IDENT, got INT instead.", "1"},
		{"macro(name: fn) {}", "expected next token to be IDENT, got FUNCTION instead.", "fn"},
		{"macro(name: expr) {}", "unknown macro parameter annotation \"expr\": expected ident", "expr"},
		{"macro(name: Ident) {}", "unknown macro parameter annotation \"Ident\": expected ident", "Ident"},
		{"macro(name: ident: ident) {}", "expected next token to be ), got : instead.", ":"},
		{"macro(name: ident,) {}", "expected next token to be IDENT, got ) instead.", ")"},
		{"macro(name: ident", "expected next token to be ), got EOF instead.", ""},
		{"fn(name: ident) {}", "parameter annotations are only allowed in macros", ":"},
		{"fn(lazy name: ident) {}", "parameter annotations are only allowed in macros", ":"},
		{"macro(lazy name: ident) {}", "expected next token to be ), got IDENT instead.", "name"},
		{"macro(name, name) {}", "duplicate macro parameter \"name\"", "name"},
		{"macro(name: ident, name) {}", "duplicate macro parameter \"name\"", "name"},
		{"macro(name, name: ident) {}", "duplicate macro parameter \"name\"", "name"},
		{"macro(name: ident, name: ident) {}", "duplicate macro parameter \"name\"", "name"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			offset := strings.LastIndex(tt.input, tt.token)
			end := offset + len(tt.token)
			checkDiagnostic(t, diagnosticCase{
				input: tt.input, message: tt.message,
				start: position(offset, 1, offset+1), end: position(end, 1, end+1),
			})
		})
	}
}
