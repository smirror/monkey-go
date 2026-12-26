package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestMatchArmBindingsAreScoped(t *testing.T) {
	result := accepted(t, "let x = 1; match some(2) { Some(x) => x, None => x }; x", nil)
	m := expressionAt(result, 1).(*ast.MatchExpression)
	binder := m.Arms[0].Pattern.Binders()[0]
	id := result.Declarations[binder]
	info := result.Bindings[id]
	if info.Kind != semantic.PatternBinding {
		t.Fatal("pattern binding kind was not recorded")
	}
	if result.Scopes[info.Scope].Kind != semantic.MatchScope {
		t.Fatal("pattern binding escaped arm scope")
	}
	if info.Mutable {
		t.Fatal("pattern binding is mutable")
	}
	read := m.Arms[0].Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	if result.References[read].Binding != id {
		t.Fatal("arm read did not resolve to pattern binder")
	}
	outer := declarationAt(t, result, 0)
	outside := expressionAt(result, 2).(*ast.Identifier)
	if result.References[outside].Binding != outer.ID {
		t.Fatal("arm shadowed outer declaration")
	}
}

func TestMatchBinderCanBeCaptured(t *testing.T) {
	result := accepted(t, "match some(1) { Some(x) => fn() { x }, None => fn() { 0 } }", nil)
	m := expressionAt(result, 0).(*ast.MatchExpression)
	id := result.Declarations[m.Arms[0].Pattern.Binders()[0]]
	fn := m.Arms[0].Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	frame := result.Frames[result.Functions[fn]]
	if _, ok := frame.Captures[id]; !ok {
		t.Fatal("closure lost its pattern binding capture")
	}
}

func TestWhilePatternScope(t *testing.T) {
	result := accepted(t, "let x=some(1); while let Some(x)=x { x }; x", nil)
	loop := result.Program.Statements[1].(*ast.WhileStatement)
	binder := result.Bindings[result.Declarations[loop.Pattern.Payload.Name]]
	if binder.Kind != semantic.IterationBinding || binder.Mutable {
		t.Fatal(binder)
	}
	read := loop.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.Identifier)
	if result.References[read].Binding != binder.ID {
		t.Fatal("body did not resolve the pattern")
	}
	outer := declarationAt(t, result, 0)
	for _, use := range []ast.Expression{loop.Condition, expressionAt(result, 2)} {
		if result.References[use.(*ast.Identifier)].Binding != outer.ID {
			t.Fatal("binder escaped the loop body")
		}
	}
}

func TestMatchBinderDoesNotEscape(t *testing.T) {
	result := analyze(t, "match some(1) { Some(x) => x, None => 0 }; x", nil)
	if result.Next != nil {
		t.Fatal("arm binder escaped to root")
	}
}
