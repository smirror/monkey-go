package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestTuplePatternBindingScope(t *testing.T) {
	result := accepted(t, "let x = 1; match (2, true) { (x,y) => fn() { x } }; x", nil)
	m := expressionAt(result, 1).(*ast.MatchExpression)
	binders := m.Arms[0].Pattern.Binders()
	for _, name := range binders {
		id := result.Declarations[name]
		binding := result.Bindings[id]
		if binding.Kind != semantic.PatternBinding {
			t.Fatal("not a pattern binding")
		}
		if result.Scopes[binding.Scope].Kind != semantic.MatchScope {
			t.Fatal("pattern binding escaped arm")
		}
	}
	outside := expressionAt(result, 2).(*ast.Identifier)
	if result.References[outside].Binding != declarationAt(t, result, 0).ID {
		t.Fatal("pattern replaced outer binding")
	}
}
