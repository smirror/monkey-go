package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestExplicitSplicesAreIndependentSyntax(t *testing.T) {
	env := object.NewEnvironment()
	program := expandMacroProgram(t, `macro pair(x) quote { [unquote(x),unquote(x)] };pair(f(1))`, env).(*ast.Program)
	expansion := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	array := expansion.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.ArrayLiteral)
	left, right := array.Elements[0].(*ast.CallExpression), array.Elements[1].(*ast.CallExpression)
	caller := expansion.Call.Arguments[0].(*ast.CallExpression)
	if left.Span() != caller.Span() || right.Span() != caller.Span() {
		t.Fatal("caller source changed")
	}
	left.Function.(*ast.Identifier).Value = "changed"
	if right.Function.String() != "f" || caller.Function.String() != "f" {
		t.Fatal("shared spliced subtree")
	}
	again := expandMacroProgram(t, `pair(21)`, env)
	if got := Eval(again, object.NewEnvironment()).Inspect(); got != "[21, 21]" {
		t.Fatal(got)
	}
}

func TestMacroCopyBudget(t *testing.T) {
	for _, src := range []string{
		`macro m(x){[x,x]};m([1,2,3])`,
		`macro m(x) quote {[unquote(x),unquote(x)]};m([1,2,3])`,
		`macro m(){[1,2,3,4,5,6,7,8]};m()`,
	} {
		env := object.NewEnvironment()
		program := parseMacroProgram(t, src)
		DefineMacros(program, env)
		expander := macroExpander{env: env, root: make(macroScope), remaining: 8}
		expander.expand(program, expander.root, 0)
		if expander.failure == nil || !strings.Contains(expander.failure.Error(), "syntax nodes") {
			t.Fatal(src, expander.failure)
		}
		if _, err := ExpandMacros(program, env); err != nil {
			t.Fatal(err)
		}
	}
}
