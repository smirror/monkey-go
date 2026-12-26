package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestStringTypeIsNotAConversion(t *testing.T) {
	assertDiagnostic(t, `String(42)`, "use string(value)")
	result := accepted(t, `fn String(x) { x }; String(42)`, nil)
	call := expressionAt(result, 1).(*ast.CallExpression)
	if result.TypeCalls[call] {
		t.Fatal("a user-defined String must resolve as a value")
	}
	accepted(t, `i64(42); f64(42)`, nil)
}

func TestTypeAliasPreservesCallableModes(t *testing.T) {
	result := accepted(t, "alias F = fn<T>(lazy T)->T; let mut f: F = fn<U>(lazy x: U)->U { x }; f<i64>(42)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if !result.TypeApplications[call.Function.(*ast.IndexExpression)] {
		t.Fatal("alias lost explicit type application")
	}
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("alias lost lazy mode")
	}
}

func TestAliasShapesAcrossSubmissions(t *testing.T) {
	first := accepted(t, "alias F = fn<T>(lazy T)->T; alias Pair = Tuple<F, Bool>; alias Factory = fn()->F;", nil)
	result := accepted(t, "let (f,_): Pair = (fn<T>(lazy x:T)->T{x},true); f<i64>(42)", first.Next)
	call := expressionAt(result, 1).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("tuple alias lost lazy mode")
	}
}

func TestNestedTypeAliasIsRejected(t *testing.T) {
	assertDiagnostic(t, "if (true) { alias X = i64; }", "type declarations must be direct top-level statements")
	assertDiagnostic(t, "let f = fn() { alias X = i64; }", "type declarations must be direct top-level statements")
}

func TestUncheckedAliasCycleDoesNotRecurse(t *testing.T) {
	accepted(t, "alias A = fn()->A; let f: A = fn(){()}; f()", nil)
}


func TestNonCallableAliasDoesNotInventMode(t *testing.T) {
	result := accepted(t, "alias X=i64|String; let f:X=1; f(42)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.UnresolvedMode {
		t.Fatal("union alias invented a callable signature")
	}
}
