package parser

import (
	"monkey-go/ast"
	"monkey-go/lexer"
	"strings"
	"testing"
)

func TestMutableDeclarationSyntax(t *testing.T) {
	p := New(lexer.New("let x = 1; let mut y = 2; let mut = 3; let mut mut = 4;"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	for i, want := range []struct {
		name string
		mut  bool
	}{{"x", false}, {"y", true}, {"mut", false}, {"mut", true}} {
		stmt := program.Statements[i].(*ast.LetStatement)
		if stmt.Name.Value != want.name || stmt.Mutable != want.mut {
			t.Fatalf("incorrect declaration: %+v", stmt)
		}
	}
	if got := program.String(); !strings.Contains(got, "let mut y = 2;") {
		t.Fatalf("rendering lost mut: %s", got)
	}
}

func TestMutableParameterAndLoopSyntax(t *testing.T) {
	p := New(lexer.New("fn(mut x, lazy mut y, mut, lazy mut) { x }; for mut item in [1] { item }; for mut in [2] { mut };"))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	fn := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	for i, want := range []struct {
		name     string
		mut, lazy bool
	}{{"x", true, false}, {"y", true, true}, {"mut", false, false}, {"mut", false, true}} {
		param := fn.Parameters[i]
		if param.Value != want.name || param.Mutable != want.mut || param.ByName != want.lazy {
			t.Fatalf("incorrect parameter: %+v", param)
		}
	}
	if !strings.HasPrefix(fn.String(), "fn(mut x, lazy mut y, mut, lazy mut)") {
		t.Fatalf("rendering lost modifiers: %s", fn.String())
	}
	first := program.Statements[1].(*ast.ForInStatement)
	second := program.Statements[2].(*ast.ForInStatement)
	if !first.Variable.Mutable || second.Variable.Mutable || second.Variable.Value != "mut" {
		t.Fatal("incorrect for binder")
	}
	if !strings.HasPrefix(first.String(), "for mut item in") {
		t.Fatalf("rendering lost loop modifier: %s", first.String())
	}
}

func TestMalformedMutModifiers(t *testing.T) {
	for _, source := range []string{"let mut x y = 1;", "fn(mut x y) {}", "fn(mut lazy x) {}", "for mut x y in [1] {}"} {
		t.Run(source, func(t *testing.T) {
			p := New(lexer.New(source))
			p.ParseProgram()
			if len(p.Errors()) == 0 {
				t.Fatal("expected syntax diagnostic")
			}
		})
	}
}
