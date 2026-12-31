package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestConstDeclarations(t *testing.T) {
	for _, tc := range []struct{ source, name, annotation string }{
		{"const LIMIT = 100;", "LIMIT", ""},
		{"const RATE: f64 = 2;", "RATE", "f64"},
		{"const xs: Array<i64> = [1, 2];", "xs", "Array<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			node := program.Statements[0].(*ast.LetStatement)
			if !node.Constant || node.Mutable || node.Name.Value != tc.name || node.TokenLiteral() != "const" {
				t.Fatalf("wrong declaration: %#v", node)
			}
			if tc.annotation != "" && (node.Name.Annotation == nil || node.Name.Annotation.String() != tc.annotation) {
				t.Fatal("missing annotation")
			}
			checkSpanText(t, node.Span(), tc.source)
		})
	}
	program := parseLocatedProgram(t, "let a=1; const b=2; b")
	if program.Statements[0].(*ast.LetStatement).Constant || !program.Statements[1].(*ast.LetStatement).Constant || len(program.Statements) != 3 {
		t.Fatal("const changed neighboring statements")
	}
}

func TestInvalidConstDeclarations(t *testing.T) {
	for _, source := range []string{"const = 1", "const mut x = 1", "const (x,y) = (1,2)", "const x;", "const x = ;", "const x: = 1"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}
