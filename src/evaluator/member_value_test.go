package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestMemberClosureCache(t *testing.T) {
	x, u := types.FreshVariable(), types.FreshVariable()
	family, _ := types.NewGenericStruct("Box", []*types.Type{x}, []types.Field{{Name: "x", Type: x}})
	a, _ := family.Apply(types.I64)
	b, _ := family.Apply(types.Bool)
	body, _ := types.Callable([]types.Parameter{{Type: u}}, u)
	poly, _ := types.QuantifyMember([]*types.Type{x, u}, body, 1)
	residual, _ := types.Quantify([]*types.Type{u}, body)
	sig, _ := types.Callable([]types.Parameter{{Type: types.Bool}}, types.Bool)
	fn := &object.Function{Signature: poly, Body: &ast.BlockStatement{}, Env: object.NewEnvironment()}
	partial := specializeCallable(fn, residual, a)
	if partial != specializeCallable(fn, residual, a) || partial == specializeCallable(fn, residual, b) {
		t.Fatal("owner cache")
	}
	first := specializeCallable(partial, sig, nil).(*object.Function)
	if first != specializeCallable(partial, sig, nil) {
		t.Fatal("lost specialized body")
	}
	if first.GenericOrigin != fn || first.Env != fn.Env {
		t.Fatal("closure identity")
	}
	if _, ok := specializeCallable(fn, sig, nil).(*object.Error); !ok {
		t.Fatal("accepted missing owner")
	}
	if specializeCallable(fn, residual, nil) != fn {
		t.Fatal("polymorphic value was prematurely instantiated")
	}
}
