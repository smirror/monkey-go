package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestEmptyAndMissingProgram(t *testing.T) {
	result := semantic.Resolve(&ast.Program{}, nil)
	if result.Next == nil || len(result.Diagnostics) != 0 {
		t.Fatal("empty program should be accepted")
	}
	missing := semantic.Resolve(nil, result.Next)
	if missing.Next != nil || len(missing.Diagnostics) != 1 {
		t.Fatal("missing program should produce a diagnostic")
	}
	if zero := semantic.Resolve(&ast.Program{}, &semantic.State{}); zero.Next == nil {
		t.Fatal("zero initial state should be usable")
	}
}

func TestExternalMutableGlobalAndBuiltinShadowing(t *testing.T) {
	state := semantic.NewState(semantic.Options{
		Builtins:  []string{"len", "len"},
		Externals: []semantic.External{{Name: "host", Mutable: true}},
	})
	host, ok := state.Lookup("host")
	if !ok || !host.Mutable {
		t.Fatal("mutable external binding missing")
	}
	result := accepted(t, "host = 1; let len = 9; len", state)
	name := expressionAt(result, 0).(*ast.InfixExpression).Left.(*ast.Identifier)
	assertReference(t, result, name, semantic.Reference{Binding: host.ID, Access: semantic.GlobalAccess, Use: semantic.Write})
}

func TestAmbiguousStateAndLaterShadow(t *testing.T) {
	first := accepted(t, "let flag = true; if (flag) {} else { let len = 1; }", nil)
	if _, ok := first.Next.Lookup("len"); ok {
		t.Fatal("path-dependent declaration fell back to builtin")
	}
	failed := analyze(t, "len", first.Next)
	if failed.Next != nil || len(failed.Diagnostics) == 0 {
		t.Fatal("path-dependent builtin shadow accepted")
	}
	accepted(t, "let len = 42; len", first.Next)
}

func TestUntakenLiteralBranchAndShortCircuit(t *testing.T) {
	accepted(t, "let x = 1; if (false) { let x = 2; } x", nil)
	accepted(t, "let x = 1; false && if (true) { let x = 2; }; x", nil)
	accepted(t, "let flag = true; if (flag) { let x = 1; } else { let y = 2; } let x = 3; let y = 4; x + y", nil)
}

func TestOrdinaryExpressionsAndHashPairs(t *testing.T) {
	accepted(t, "let x = -1; let data = {1: [x, 2.0], 2: [3, 4]}; !false && data[1][0] == x", nil)
	accepted(t, "let x = 1; {\"b\": x, \"a\": x}; x", nil)
}

func TestPrivateCallableIsNotPersisted(t *testing.T) {
	first := accepted(t, "let f = fn() { let local = fn(lazy x) { x }; local(1) }; f()", nil)
	fn := functionAt(first, 0)
	local := fn.Body.Statements[0].(*ast.LetStatement).Name
	id := first.Declarations[local]
	second := accepted(t, "f()", first.Next)
	if _, exists := second.Bindings[id]; exists {
		t.Fatal("previous function-local declaration leaked into new analysis")
	}
}

func TestMacroAssignmentTargets(t *testing.T) {
	result := accepted(t, "let mut x = 1; let identity = macro(a) { a }; identity(x) += 2; x", nil)
	binding := declarationAt(t, result, 0)
	update := expressionAt(result, 1).(*ast.InfixExpression)
	target := update.Left.(*ast.MacroExpansion).Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	assertReference(t, result, target, semantic.Reference{Binding: binding.ID, Access: semantic.GlobalAccess, Use: semantic.ReadWrite})
	assertDiagnostic(t, "let target = macro() { let x = 1; x }; target() = 2", "left side of assignment must be an identifier")
	assertDiagnostic(t, "let target = macro() { return 1; }; target() = 2", "left side of assignment must be an identifier")
}

func TestModuleImportShadowAndAlias(t *testing.T) {
	result := accepted(t, "let import = fn(x) { x }; let result = import(1); result", nil)
	if declarationAt(t, result, 1).Kind != semantic.GlobalBinding {
		t.Fatal("shadowed import marked as a module")
	}
	accepted(t, "let value = fn(x) { x }(1); value", nil)
}

func TestLazyParameterCapturedByNestedFunction(t *testing.T) {
	result := accepted(t, "let f = fn(lazy x) { fn() { x } }; f(42)", nil)
	outer := functionAt(result, 0)
	inner := outer.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	param := result.Declarations[outer.Parameters[0]]
	assertCapture(t, result.Frames[result.Functions[inner]], semantic.Capture{Binding: param, ByCell: true})
}

func TestHandBuiltUnexpandedMacroIsDiagnosed(t *testing.T) {
	program := &ast.Program{Statements: []ast.Statement{
		&ast.ExpressionStatement{Expression: &ast.MacroLiteral{}},
	}}
	result := semantic.Resolve(program, nil)
	if result.Next != nil || len(result.Diagnostics) != 1 {
		t.Fatal("unexpanded macro syntax accepted")
	}
}
