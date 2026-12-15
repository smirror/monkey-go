package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestLoopTargetAndIterationScope(t *testing.T) {
	result := accepted(t, "outer: for i in [1] { while true { continue outer; break; } }", nil)
	outer := result.Program.Statements[0].(*ast.ForInStatement)
	inner := outer.Body.Statements[0].(*ast.WhileStatement)
	assertLoopControl(t, result, inner.Body.Statements[0], outer)
	assertLoopControl(t, result, inner.Body.Statements[1], inner)
	binding := result.Bindings[result.Declarations[outer.Variable]]
	if binding.Kind != semantic.IterationBinding || binding.Scope != result.Loops[outer].Scope {
		t.Fatal("loop binder lost iteration scope")
	}
	scope := result.Scopes[binding.Scope]
	if scope.Kind != semantic.IterationScope {
		t.Fatal("loop-local cell lifetime not recorded")
	}
}

func assertLoopControl(t *testing.T, result *semantic.Analysis, control, target ast.Statement) {
	t.Helper()
	if result.Controls[control] == 0 || result.Controls[control] != result.Loops[target].ID {
		t.Fatal("incorrect resolved loop target")
	}
}

func TestDefiniteBranchBindings(t *testing.T) {
	result := accepted(t, "if (true) { let x = 1; } x", nil)
	branch := expressionAt(result, 0).(*ast.IfExpression)
	binder := branch.Consequence.Statements[0].(*ast.LetStatement).Name
	assertReference(t, result, expressionAt(result, 1).(*ast.Identifier), semantic.Reference{Binding: result.Declarations[binder], Access: semantic.GlobalAccess})
	accepted(t, "let flag = true; let mut x = 0; if (flag) { x += 1; } x", nil)
	accepted(t, "let flag = true; if (flag) { let x = 1; } let x = 2; x", nil)
	accepted(t, "true && if (true) { let x = 1; }; x", nil)
}

func TestPathDependentAndRepeatedDeclarations(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let flag = true; if (flag) { let x = 1; } x", "path-dependent binding: x"},
		{"let flag = false; let x = 1; if (flag) { let x = 2; } x", "path-dependent binding: x"},
		{"let flag = true; flag && if (true) { let x = 1; }; x", "path-dependent binding: x"},
		{"while if (true) { let x = 1; } else { false } {}", "declaration escapes a repeated while condition"},
		{"let f = fn(lazy x) { x }; outer: while true { f(if (true) { break outer; }); }", "loop control target is outside"},
		{"let relay = macro(body) { fn() { body; }(); }; outer: while true { relay(if (true) { break outer; }); }", "loop control target is outside"},
	} {
		t.Run(tc.source, func(t *testing.T) { assertDiagnostic(t, tc.source, tc.message) })
	}
}

func TestHygienicMacroBindings(t *testing.T) {
	for _, source := range []string{
		"let x = 10; let m = macro(arg) { let x = 1; arg + x }; m(x)",
		"let x = 10; macro m(x) quote { let x = 1; unquote(x) + x }; m(x)",
	} {
		assertHygienicBindings(t, accepted(t, source, nil))
	}
}

func assertHygienicBindings(t *testing.T, result *semantic.Analysis) {
	t.Helper()
	global := declarationAt(t, result, 0)
	expansion := expressionAt(result, 1).(*ast.MacroExpansion)
	decl := expansion.Body.Statements[0].(*ast.LetStatement)
	expr := expansion.Body.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	private := result.Bindings[result.Declarations[decl.Name]]
	if private.Symbol.Context == nil || private.ID == global.ID {
		t.Fatal("macro private binder lost its hygiene")
	}
	assertReference(t, result, expr.Left.(*ast.Identifier), semantic.Reference{Binding: global.ID, Access: semantic.GlobalAccess})
	assertReference(t, result, expr.Right.(*ast.Identifier), semantic.Reference{Binding: private.ID, Access: semantic.LocalAccess})
}

func TestMacroExportAndDefinitionScope(t *testing.T) {
	result := accepted(t, "let helper = 42; let export = macro(name: ident) { let name = helper; }; export(answer); answer", nil)
	helper := declarationAt(t, result, 0)
	expansion := expressionAt(result, 1).(*ast.MacroExpansion)
	decl := expansion.Body.Statements[0].(*ast.LetStatement)
	assertReference(t, result, decl.Value.(*ast.Identifier), semantic.Reference{Binding: helper.ID, Access: semantic.GlobalAccess})
	exported := result.Bindings[result.Declarations[decl.Name]]
	if exported.Kind != semantic.GlobalBinding {
		t.Fatal("explicit binder did not reach caller scope")
	}
	assertReference(t, result, expressionAt(result, 2).(*ast.Identifier), semantic.Reference{Binding: exported.ID, Access: semantic.GlobalAccess})
}

func TestMacroLabelUsesCallerIdentity(t *testing.T) {
	result := accepted(t, "let relay = macro(body) { outer: for j in [1] { body; } }; outer: for i in [1] { relay(if (true) { break outer; }); }", nil)
	outer := result.Program.Statements[0].(*ast.ForInStatement)
	expansion := outer.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.MacroExpansion)
	inner := expansion.Body.Statements[0].(*ast.ForInStatement)
	cond := inner.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	assertLoopControl(t, result, cond.Consequence.Statements[0], outer)
}
