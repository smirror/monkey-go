package typecheck

import (
	"testing"

	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func TestAssociatedIdentityRequiresAcceptedAnalysis(t *testing.T) {
	var rejected Result
	if id, owner := rejected.AssociatedReference(&ast.FieldExpression{}); id != 0 || owner != "" {
		t.Fatal("invalid analysis supplied a callable identity")
	}
	state := NewState(semantic.Options{})
	if id := state.AssociatedBinding(types.ID("unknown"), "missing"); id != 0 {
		t.Fatal("missing member resolved", id)
	}
}
