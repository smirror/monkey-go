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

func TestQuantifiedAlphaIdentityAndFreshInstances(t *testing.T) {
	a, b := FreshVariable(), FreshVariable()
	first, second := identityType(t, a, false), identityType(t, b, false)
	if !Equal(first, second) || !Concrete(first) || !Assignable(first, second) {
		t.Fatal("alpha-equivalent closed callable types differ")
	}
	if Equal(first, identityType(t, b, true)) {
		t.Fatal("quantification erased argument mode")
	}
	one, two := Instantiate(first), Instantiate(first)
	if Equal(one.Parameters()[0].Type, two.Parameters()[0].Type) {
		t.Fatal("instantiation reused variables")
	}
	var solver Solver
	if err := solver.Unify(one.Parameters()[0].Type, I64); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(one.Arguments()[0]), I64) || Concrete(solver.Resolve(two)) {
		t.Fatal("one instantiation specialized another")
	}
	if !Equal(solver.Resolve(first), first) {
		t.Fatal("closed scheme was specialized")
	}
}

func TestNestedQuantifiersAndCaptureAvoidance(t *testing.T) {
	outer, inner := FreshVariable(), FreshVariable()
	body, _ := Callable([]Parameter{{Type: inner}}, outer)
	poly, err := Quantify([]*Type{inner}, body)
	if err != nil {
		t.Fatal(err)
	}
	if Concrete(poly) || len(FreeVariables(poly)) != 1 || FreeVariables(poly)[outer.ID()] == nil {
		t.Fatal("nested quantifier captured an outer free variable")
	}
	replacement := Substitute(poly, map[ID]*Type{outer.ID(): inner})
	if replacement == nil || Concrete(replacement) || FreeVariables(replacement)[inner.ID()] == nil {
		t.Fatal("substitution accidentally captured a free variable")
	}
	if Equal(replacement.BoundVariables()[0], inner) {
		t.Fatal("colliding binder was not renamed")
	}
	outerFn, _ := Callable([]Parameter{{Type: poly}}, outer)
	closed, err := Quantify([]*Type{outer}, outerFn)
	if err != nil || !Concrete(closed) {
		t.Fatalf("nested rank type is not closed: %v", err)
	}
	opened := Instantiate(closed)
	innerPoly := opened.Parameters()[0].Type
	if innerPoly.Kind() != Quantified || len(FreeVariables(innerPoly)) != 1 {
		t.Fatal("instantiation erased an inner quantifier")
	}
}

func TestQuantifierProtectsBoundVariablesFromSolver(t *testing.T) {
	v := FreshVariable()
	poly := identityType(t, v, false)
	var solver Solver
	if err := solver.Unify(v, Text); err != nil {
		t.Fatal(err)
	}
	if !Equal(poly, solver.Resolve(poly)) {
		t.Fatal("external constraint captured a quantified binder")
	}
}
