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

func TestNestedQuantifiersAndCaptureAvoidance(t *testing.T) {
	outer, inner := FreshVariable(), FreshVariable()
	body, _ := Callable([]Parameter{{Type: inner}}, outer)
	poly, err := Quantify([]*Type{inner}, body)
	if err != nil {
		t.Fatal(err)
	}
	if Concrete(poly) {
		t.Fatal("open quantifier considered concrete")
	}
	if free := FreeVariables(poly); len(free) != 1 {
		t.Fatalf("wrong free variables: %v", free)
	}
	if FreeVariables(poly)[outer.ID()] == nil {
		t.Fatal("outer variable was captured")
	}
	replacement := Substitute(poly, map[ID]*Type{outer.ID(): inner})
	if replacement == nil {
		t.Fatal("substitution failed")
	}
	if Concrete(replacement) {
		t.Fatal("free variable was captured")
	}
	if FreeVariables(replacement)[inner.ID()] == nil {
		t.Fatal("replacement disappeared")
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

func TestQuantifierSubstitutionAcrossCompositeTypes(t *testing.T) {
	v, outer := FreshVariable(), FreshVariable()
	option, _ := Apply(Option, outer)
	union, _ := Join(v, option)
	body, _ := Callable([]Parameter{{Type: v}}, union)
	poly, _ := Quantify([]*Type{v}, body)
	var solver Solver
	if err := solver.Unify(outer, I64); err != nil {
		t.Fatal(err)
	}
	resolved := solver.Resolve(poly)
	if !Concrete(resolved) {
		t.Fatal("outer free variable not resolved")
	}
	if FreeVariables(resolved)[v.ID()] != nil {
		t.Fatal("bound variable became free")
	}
	if !Equal(Substitute(I64, nil), I64) {
		t.Fatal("primitive substitution changed value")
	}
	if Substitute(nil, nil) != nil {
		t.Fatal("invalid descriptor became valid")
	}
	if !Equal(Instantiate(I64), I64) {
		t.Fatal("monomorphic instantiation changed type")
	}
}

func TestQuantifiedRuntimeDescriptor(t *testing.T) {
	v := FreshVariable()
	poly := identityType(t, v, false)
	if _, err := Binary("==", poly, poly); err != nil {
		t.Fatal(err)
	}
	wide, _ := Numeric(Integer, 32, true)
	fn, _ := Callable([]Parameter{{Type: v}}, wide)
	unsupported, _ := Quantify([]*Type{v}, fn)
	if _, err := Binary("==", unsupported, unsupported); err == nil {
		t.Fatal("unsupported numeric width hidden inside quantifier")
	}
}
