package types

import "testing"

func identityType(t *testing.T, variable *Type, lazy bool) *Type {
	t.Helper()
	body, err := Callable([]Parameter{{Type: variable, ByName: lazy}}, variable)
	if err != nil {
		t.Fatal(err)
	}
	typ, err := Quantify([]*Type{variable}, body)
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

func TestQuantifiedAlphaIdentity(t *testing.T) {
	a, b := FreshVariable(), FreshVariable()
	first, second := identityType(t, a, false), identityType(t, b, false)
	if !Equal(first, second) {
		t.Fatal("alpha-equivalent callables differ")
	}
	if !Concrete(first) {
		t.Fatal("closed quantifier not concrete")
	}
	if !Assignable(first, second) {
		t.Fatal("alpha-equivalent callables are not assignable")
	}
	if Equal(first, identityType(t, b, true)) {
		t.Fatal("quantification erased argument mode")
	}
}

func TestFreshInstancesAreIndependent(t *testing.T) {
	first := identityType(t, FreshVariable(), false)
	one, two := Instantiate(first), Instantiate(first)
	if Equal(one.Parameters()[0].Type, two.Parameters()[0].Type) {
		t.Fatal("instantiation reused variables")
	}
	var solver Solver
	if err := solver.Unify(one.Parameters()[0].Type, I64); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(one.Arguments()[0]), I64) {
		t.Fatal("instance did not resolve")
	}
	if Concrete(solver.Resolve(two)) {
		t.Fatal("one instantiation specialized another")
	}
	if !Equal(solver.Resolve(first), first) {
		t.Fatal("closed scheme was specialized")
	}
}

func TestQuantifyRejectsInvalidBinderLists(t *testing.T) {
	v, w := FreshVariable(), FreshVariable()
	body, _ := Callable([]Parameter{{Type: v}}, v)
	for _, vars := range [][]*Type{nil, {nil}, {I64}, {v, v}, {w}} {
		if _, err := Quantify(vars, body); err == nil {
			t.Errorf("accepted invalid quantifier %v", vars)
		}
	}
	if _, err := Quantify([]*Type{v}, v); err == nil {
		t.Fatal("non-callable quantifier accepted")
	}
}

