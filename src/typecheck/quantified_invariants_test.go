package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"testing"
)

func TestQuantifyRejectsNonCallableDescriptor(t *testing.T) {
	v := types.FreshVariable()
	array := construct(types.Array, v)
	c := checker{result: &Result{}}
	param := &ast.TypeExpression{}
	if c.quantify([]*ast.TypeExpression{param}, []*types.Type{v}, array) != nil {
		t.Fatal("quantified a non-callable descriptor")
	}
	if len(c.result.Diagnostics) != 1 {
		t.Fatal("missing quantifier invariant diagnostic")
	}
}

func TestGeneralizeRejectsNonCallableDescriptor(t *testing.T) {
	v := types.FreshVariable()
	array := construct(types.Array, v)
	fn := &ast.FunctionLiteral{}
	c := checker{result: &Result{Analysis: &semantic.Analysis{
		Functions: map[*ast.FunctionLiteral]semantic.FrameID{fn: 1},
		Frames:    map[semantic.FrameID]*semantic.Frame{1: {}},
	}}}
	if c.generalize(fn, 0, array) != nil {
		t.Fatal("generalized a non-callable descriptor")
	}
	if len(c.result.Diagnostics) != 1 {
		t.Fatal("missing generalization invariant diagnostic")
	}
}
