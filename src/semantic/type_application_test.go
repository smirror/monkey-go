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
	if choice == nil || len(choice.TypeDiagnostics) != 0 {
		t.Fatalf("expected valid type argument: %+v", choice)
	}
	if result.CandidateBoundaryErrors[frame] {
		t.Fatalf("type argument inherited value propagation: %+v", choice)
	}
	if reports := choice.SelectValue(result); len(reports) != 1 || !result.CandidateBoundaryErrors[frame] {
		t.Fatalf("lost deferred propagation error: %+v", reports)
	}
}

func TestResolveTypeOnlyBracketWithoutValueFallback(t *testing.T) {
	result := accepted(t, "let a = [1]; a[fn(i64)->i64,String](1)", nil)
	index := expressionAt(result, 1).(*ast.CallExpression).Function.(*ast.IndexExpression)
	if !result.TypeApplications[index] {
		t.Fatal("type-only bracket was treated as a value index")
	}
}

func TestMemberShorthandKeepsValueCapturesSeparate(t *testing.T) {
	for _, arg := range []string{"[i]", "[i;]", "(i,i?)", "{i:[i]}", "i[i]", "i.T", "i | i", "i[i,i]"} {
		t.Run(arg, func(t *testing.T) {
			result := accepted(t, "let mut i=0; let box=0; let f=fn(){box.values["+arg+"]()}", nil)
			fn := functionAt(result, 2)
			frame := result.Frames[result.Functions[fn]]
			i := declarationAt(t, result, 0)
			call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			index := call.Function.(*ast.IndexExpression)
			alt := result.MemberBrackets[index]
			if _, captured := frame.Captures[i.ID]; alt == nil || captured {
				t.Fatalf("missing alternative or premature capture for %s", arg)
			}
			if reports := alt.SelectValue(result); len(reports) != 0 {
				t.Fatal(reports)
			}
			assertCapture(t, frame, semantic.Capture{Binding: i.ID, ByCell: true})
		})
	}
}

func TestMacroCoordinatesWithCallsKeepValueSemantics(t *testing.T) {
	result := accepted(t, `let box=0; let f=fn(){42}; let at=macro(x){box.values[{x:x}]()}; at(f())`, nil)
	if len(result.MemberBrackets) != 0 {
		t.Fatal("call in coordinate treated as type syntax")
	}
}
