package semantic_test

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func assertHoleScope(t *testing.T, result *semantic.Analysis, expr ast.Expression, want map[string]semantic.BindingID) {
	t.Helper()
	hole := expr.(*ast.HoleExpression)
	if got := result.HoleScopes[hole]; got == nil || !maps.Equal(got, want) {
		t.Fatalf("scope at %s: got %#v, want %#v", hole, got, want)
	}
}

func TestHoleScopesSnapshotEachOccurrence(t *testing.T) {
	result := accepted(t, `?same; let print = 1; let later = ?same; let print = 2`, nil)
	assertHoleScope(t, result, expressionAt(result, 0), map[string]semantic.BindingID{})
	initializer := result.Program.Statements[2].(*ast.LetStatement).Value
	assertHoleScope(t, result, initializer, map[string]semantic.BindingID{
		"print": declarationAt(t, result, 1).ID,
	})
}

func TestHoleScopeIncludesNearestBindingsWithoutCaptures(t *testing.T) {
	result := accepted(t, `
		let x = 0; let global = 1;
		fn outer(p) {
			let x = 2;
			fn helper() { 3 }
			fn inner(q) { ?goal }
			let later = 4;
		}`, nil)
	outer := functionAt(result, 2)
	body := outer.Body.Statements
	innerDecl := body[2].(*ast.LetStatement)
	inner := innerDecl.Value.(*ast.FunctionLiteral)
	hole := inner.Body.Statements[0].(*ast.ExpressionStatement).Expression
	assertHoleScope(t, result, hole, map[string]semantic.BindingID{
		"global": declarationAt(t, result, 1).ID,
		"outer":  declarationAt(t, result, 2).ID,
		"p":      result.Declarations[outer.Parameters[0]],
		"x":      result.Declarations[body[0].(*ast.LetStatement).Name],
		"helper": result.Declarations[body[1].(*ast.LetStatement).Name],
		"inner":  result.Declarations[innerDecl.Name],
		"q":      result.Declarations[inner.Parameters[0]],
	})
	if len(result.References) != 0 {
		t.Fatal("hole created a reference")
	}
	for _, frame := range result.Frames {
		if len(frame.Captures) != 0 {
			t.Fatalf("hole created captures: %+v", frame.Captures)
		}
	}
}

func TestHoleScopePreservesCallerNamesInMacro(t *testing.T) {
	result := accepted(t, `let x = 1; let m = macro(arg) { let x = 2; arg }; m(?goal)`, nil)
	expansion := expressionAt(result, 1).(*ast.MacroExpansion)
	hole := expansion.Body.Statements[1].(*ast.ExpressionStatement).Expression
	assertHoleScope(t, result, hole, map[string]semantic.BindingID{
		"x": declarationAt(t, result, 0).ID,
	})
}

func TestHoleScopeAmbiguousNameHidesOuterBinding(t *testing.T) {
	result := accepted(t, `let x = 0; fn f(flag) { if (flag) { let x = 1; }; ?goal }`, nil)
	fn := functionAt(result, 1)
	hole := fn.Body.Statements[1].(*ast.ExpressionStatement).Expression
	assertHoleScope(t, result, hole, map[string]semantic.BindingID{
		"f":    declarationAt(t, result, 1).ID,
		"flag": result.Declarations[fn.Parameters[0]],
	})
}
