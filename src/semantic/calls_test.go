package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestDeferredFrameCapturesCallerBinding(t *testing.T) {
	result := accepted(t, "let mut n = 0; let f = fn(lazy x) { x }; f(n += 1)", nil)
	n := declarationAt(t, result, 0)
	call := expressionAt(result, 2).(*ast.CallExpression)
	arg := result.Calls[call].Arguments[0]
	if arg.Mode != semantic.ByName || result.Frames[arg.Frame].Kind != semantic.DeferredFrame {
		t.Fatal("lazy argument missing thunk frame")
	}
	assertCapture(t, result.Frames[arg.Frame], semantic.Capture{Binding: n.ID, ByCell: true})
	update := call.Arguments[0].(*ast.InfixExpression)
	assertReference(t, result, update.Left.(*ast.Identifier), semantic.Reference{Binding: n.ID, Access: semantic.CaptureAccess, Use: semantic.ReadWrite})
}

func TestKnownEagerAndCallableAlias(t *testing.T) {
	result := accepted(t, "let f = fn(lazy x) { x }; let alias = f; alias(42); print(42); fn(x) { x }(42)", nil)
	for _, tc := range []struct {
		index int
		mode  semantic.ArgumentMode
	}{{2, semantic.ByName}, {3, semantic.Eager}, {4, semantic.Eager}} {
		call := expressionAt(result, tc.index).(*ast.CallExpression)
		if got := result.Calls[call].Arguments[0].Mode; got != tc.mode {
			t.Fatalf("argument %d mode %v, want %v", tc.index, got, tc.mode)
		}
	}
}

func TestUnresolvedCallableModeIsExplicit(t *testing.T) {
	result := accepted(t, "let x = 1; let apply = fn(f) { f(x) }; apply(fn(x) { x })", nil)
	fn := functionAt(result, 1)
	call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	arg := result.Calls[call].Arguments[0]
	if arg.Mode != semantic.UnresolvedMode || result.Frames[arg.Frame].Kind != semantic.CandidateFrame {
		t.Fatal("unknown callable silently assumed eager")
	}
	assertCapture(t, result.Frames[arg.Frame], semantic.Capture{Binding: declarationAt(t, result, 0).ID, ByCell: false})
}

func TestCandidateDeclarationAndReturnRequireMode(t *testing.T) {
	assertDiagnostic(t, "fn(f) { f(if (true) { let x = 1; }); }", "argument declaration requires a resolved evaluation mode")
	assertDiagnostic(t, "fn(f) { f(if (true) { return 1; }); }", "return in argument requires a resolved evaluation mode")
}

func TestMutableCallableCannotKeepStaleSignature(t *testing.T) {
	result := accepted(t, "let mut f = fn(lazy x) { x }; f = fn(x) { x }; f(1)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.UnresolvedMode {
		t.Fatal("mutable callable incorrectly retained initial signature")
	}
}
