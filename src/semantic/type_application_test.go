package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestResolveExplicitTypeApplication(t *testing.T) {
	result := accepted(t, "let f = fn[T](lazy x: T) -> T { x }; f[i64](1)", nil)
	call := expressionAt(result, 1).(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if !result.TypeApplications[index] {
		t.Fatal("known function did not select the type alternative")
	}
	if _, ok := result.References[index.Index.(*ast.Identifier)]; ok {
		t.Fatal("type name resolved as a runtime value")
	}
	if got := result.Calls[call].Arguments[0].Mode; got != semantic.ByName {
		t.Fatalf("call mode = %v, want lazy", got)
	}
}

func TestResolveAmbiguousValueIndex(t *testing.T) {
	result := accepted(t, "let a = [fn(x) { x }]; let i = 0; a[i](1)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if result.TypeApplications[index] {
		t.Fatal("value indexing selected type application")
	}
	name := index.Index.(*ast.Identifier)
	if result.References[name].Binding != declarationAt(t, result, 1).ID {
		t.Fatal("ordinary index did not resolve its value name")
	}
}

func TestOptionalBracketDefersPropagationBoundary(t *testing.T) {
	result := accepted(t, "let box=0; let i=0; let mut f=fn(x){x}; f(box.values[i?]())", nil)
	call := expressionAt(result, 3).(*ast.CallExpression)
	frame := result.Calls[call].Arguments[0].Frame
	index := call.Arguments[0].(*ast.CallExpression).Function.(*ast.IndexExpression)
	choice := result.MemberBrackets[index]
	if choice == nil || len(choice.TypeDiagnostics) != 0 || result.CandidateBoundaryErrors[frame] {
		t.Fatalf("type argument inherited value propagation: %+v", choice)
	}
	if reports := choice.SelectValue(result); len(reports) != 1 || !result.CandidateBoundaryErrors[frame] {
		t.Fatalf("lost deferred propagation error: %+v", reports)
	}
}

func TestResolveTypeOnlyBracketWithoutValueFallback(t *testing.T) {
	result := accepted(t, "let a = [1]; a[i64 | None,String](1)", nil)
	index := expressionAt(result, 1).(*ast.CallExpression).Function.(*ast.IndexExpression)
	if !result.TypeApplications[index] {
		t.Fatal("type-only bracket was treated as a value index")
	}
}
