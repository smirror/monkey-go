package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestCallableBaseDoesNotGrantCallableModes(t *testing.T) {
	first := accepted(t, `type F fn<T>(lazy T)->T`, nil)
	result := accepted(t, `let f:F=F(fn<U>(lazy x:U)->U{x}); f(42)`, first.Next)
	call := expressionAt(result, 1).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.UnresolvedMode {
		t.Fatal("independent type inherited callable mode")
	}
}

func TestInlineTupleCallableModes(t *testing.T) {
	result := accepted(t, `let (f,_): Tuple<fn<T>(lazy T)->T,Bool> = (fn<T>(lazy x:T)->T{x},true); f<i64>(42)`, nil)
	call := expressionAt(result, 1).(*ast.CallExpression)
	if !result.TypeApplications[call.Function.(*ast.IndexExpression)] || result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("inline callable lost explicit type application or lazy mode")
	}
}

func TestNestedIndependentTypeIsRejected(t *testing.T) {
	assertDiagnostic(t, "if (true) { type X i64; }", "type declarations must be direct top-level statements")
	assertDiagnostic(t, "let f = fn() { type X i64; }", "type declarations must be direct top-level statements")
}
