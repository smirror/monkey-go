package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestSliceSyntaxAndSpan(t *testing.T) {
	for _, tc := range []struct {
		source      string
		start, stop bool
	}{
		{"a[1:3]", true, true},
		{"a[:3]", false, true},
		{"a[-2:]", true, false},
		{"a[:]", false, false},
		{"a[lo:hi]", true, true},
	} {
		t.Run(tc.source, func(t *testing.T) {
			program := parseLocatedProgram(t, tc.source)
			node := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.SliceExpression)
			checkSpanText(t, node.Span(), tc.source)
			if (node.Start != nil) != tc.start || (node.Stop != nil) != tc.stop {
				t.Fatal("incorrect omitted endpoints")
			}
			checkSliceCopy(t, node)
		})
	}
	parseLocatedProgram(t, "a[lo:hi].len()")
	parseLocatedProgram(t, "a[1:][0]")
	parseLocatedProgram(t, "a[i][:]")
	for _, source := range []string{"m[:,:]", "m[lo:hi,1:2]", "m[1:, :n]"} {
		program := parseLocatedProgram(t, source)
		node := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.SliceExpression)
		checkSpanText(t, node.Span(), source)
		if node.Columns == nil {
			t.Fatal("missing column range")
		}
		checkSliceCopy(t, node)
	}
}

func checkSliceCopy(t *testing.T, node *ast.SliceExpression) {
	t.Helper()
	copyNode := ast.Modify(node, func(n ast.Node) ast.Node { return n }).(*ast.SliceExpression)
	if copyNode == node || copyNode.Left == node.Left {
		t.Fatal("slice AST was not copied")
	}
	if copyNode.String() != node.String() {
		t.Fatal("copied slice AST changed")
	}
}

func TestSliceStepDiagnostic(t *testing.T) {
	for _, source := range []string{"a[::2]", "a[1:3:2]", "m[:, 2::-1]"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		d := p.Diagnostics()
		if len(d) == 0 || !strings.Contains(d[0].Message, "slice steps") {
			t.Fatalf("%s: %v", source, d)
		}
		checkSpanText(t, d[0].Span, ":")
	}
}

func TestUnsupportedSliceGrammar(t *testing.T) {
	for _, source := range []string{"a[::2]", "a[1:3:2]", "a[1:2,0]", "a[0,1:2]", "a[1:"} {
		p := New(lexer.New(source))
		p.ParseProgram()
		if len(p.Errors()) == 0 {
			t.Fatalf("accepted %q", source)
		}
	}
}
