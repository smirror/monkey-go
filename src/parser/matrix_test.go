package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestMatrixLiteralShapes(t *testing.T) {
	for _, tc := range []struct {
		source string
		rows, columns int
		want string
	}{
		{"[1,2;3,4]", 2, 2, "[1, 2; 3, 4]"},
		{"[1,2;]", 1, 2, "[1, 2;]"},
		{"[1;2;3]", 3, 1, "[1; 2; 3]"},
		{"[1;]", 1, 1, "[1;]"},
		{"[1,2;3,4;]", 2, 2, "[1, 2; 3, 4]"},
		{"[1,2;\n3,4]", 2, 2, "[1, 2; 3, 4]"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			m := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MatrixLiteral)
			if !m.ValidShape() || m.Rows != tc.rows || m.Columns != tc.columns || m.String() != tc.want {
				t.Fatalf("unexpected matrix: %#v, %s", m, m.String())
			}
			checkSpanText(t, m.Span(), tc.source)
		})
	}
	for _, source := range []string{"[]", "[1,]", "[1,2,]", "[1,2]", "[[1,2],[3]]"} {
		program := parseLocatedProgram(t, source)
		if _, ok := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ArrayLiteral); !ok {
			t.Fatalf("ordinary array changed: %s", source)
		}
	}
}

func TestMatrixLiteralRejectsInvalidShape(t *testing.T) {
	for _, source := range []string{"[1,2;3]", "[1;2,3]"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if !strings.Contains(strings.Join(p.Errors(), "\n"), "matrix rows must have equal length") {
			t.Fatalf("missing shape diagnostic: %v", p.Errors())
		}
	}
	for _, source := range []string{"[;]", "[1;;2]", "[1,;2]", "[1;2", "[1;2,]"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted invalid literal: %s", source)
		}
	}
}
