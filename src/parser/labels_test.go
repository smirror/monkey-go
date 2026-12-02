package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"strings"
	"testing"
)

func TestLabeledLoopIdentityAndSource(t *testing.T) {
	source := "outer: for i in [1] { inner: while true { break outer; continue inner; } }"
	program := parseLocatedProgram(t, source)
	outer := program.Statements[0].(*ast.ForInStatement)
	inner := outer.Body.Statements[0].(*ast.WhileStatement)
	checkSpanText(t, outer.Span(), source)
	checkSpanText(t, outer.Label.Token.Span, "outer")
	checkSpanText(t, inner.Label.Token.Span, "inner")
	exit := inner.Body.Statements[0].(*ast.BreakStatement)
	next := inner.Body.Statements[1].(*ast.ContinueStatement)
	assertLabelReference(t, exit.Label, outer.Label, "outer")
	assertLabelReference(t, next.Label, inner.Label, "inner")
	if !strings.HasPrefix(outer.String(), "outer: for i in") {
		t.Fatal("loop label was lost in rendering")
	}
	if exit.String() != "break outer;" || next.String() != "continue inner;" {
		t.Fatal("control label was lost in rendering")
	}
}

func assertLabelReference(t *testing.T, ref, declaration ast.LoopLabel, name string) {
	t.Helper()
	if !ref.Matches(declaration) || ref.Name() != name {
		t.Fatal("incorrect label target")
	}
	checkSpanText(t, ref.Token.Span, name)
}

func TestLabeledLoopReuseAndNamespaces(t *testing.T) {
	for _, source := range []string{
		"let outer = 1; outer: while true { break outer; } outer",
		"again: for i in [] { break again } again: while false { continue again }",
		"outer: while true { for i in if (true) { break outer; } else { [] } {} }",
		"outer: for i in [] { break\nouter }",
	} {
		t.Run(source, func(t *testing.T) { parseForTest(t, source) })
	}
}

func TestInvalidLoopLabels(t *testing.T) {
	for _, tc := range []struct {
		source, message string
	}{
		{"label: 1", "label must precede for or while"},
		{"outer: for i in [] { inner: while true { break missing; } }", "unknown loop label: missing"},
		{"outer: while true { outer: for i in [] {} }", "duplicate active loop label: outer"},
		{"outer: while if (true) { break outer; } {}", "unknown loop label: outer"},
		{"outer: for i in if (true) { continue outer; } {}", "unknown loop label: outer"},
		{"outer: while true { let f = fn() { break outer; }; }", "unknown loop label: outer"},
		{"outer: while true {} break outer;", "unknown loop label: outer"},
		{"outer: while true { break 2; }", "break does not take a value"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			p := New(lexer.New(tc.source))
			p.ParseProgram()
			for _, message := range p.Errors() {
				if message == tc.message {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.message, p.Errors())
		})
	}
}
