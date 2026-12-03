package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestMultidimensionalIndexCoordinates(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int
	}{
		{"array[i]", 1},
		{"matrix[i, j]", 2},
		{"tensor[i, j+1, -k]", 3},
		{"[[1, 2]][0, 1]", 2},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			index := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IndexExpression)
			if len(index.Indices()) != tc.want {
				t.Fatalf("got %d indices, want %d", len(index.Indices()), tc.want)
			}
			checkSpanText(t, index.Span(), tc.source)
		})
	}
	program := parseLocatedProgram(t, "matrix[i,j] = 99")
	assignment := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	if len(assignment.Left.(*ast.IndexExpression).Indices()) != 2 {
		t.Fatal("assignment lost coordinates")
	}
}

func TestChainedSubscriptsRejected(t *testing.T) {
	for _, source := range []string{"matrix[i][j]", "matrix[0][0] = 99", "tensor[0, 1][2]", "(matrix[0])[1]"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if !strings.Contains(strings.Join(p.Errors(), "\n"), "comma-separated coordinates") {
				t.Fatalf("missing chained-subscript diagnostic: %v", p.Errors())
			}
		})
	}
	for _, source := range []string{"matrix[]", "matrix[1,]", "matrix[,1]"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted invalid syntax %q", source)
		}
	}
}
