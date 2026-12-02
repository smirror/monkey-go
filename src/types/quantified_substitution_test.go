package types

import "testing"

func openQuantifier(t *testing.T) (*Type, *Type, *Type) {
	t.Helper()
	outer, inner := FreshVariable(), FreshVariable()
	body, _ := Callable([]Parameter{{Type: inner}}, outer)
	poly, err := Quantify([]*Type{inner}, body)
	if err != nil {
		t.Fatal(err)
	}
	return poly, outer, inner
}

func TestQuantifierFreeVariables(t *testing.T) {
	poly, outer, _ := openQuantifier(t)
	if Concrete(poly) {
		t.Fatal("open quantifier considered concrete")
	}
	free := FreeVariables(poly)
	if len(free) != 1 {
		t.Fatalf("wrong free variables: %v", free)
	}
	if free[outer.ID()] == nil {
		t.Fatal("outer variable was captured")
	}
}

func TestQuantifierAvoidsSubstitutionCapture(t *testing.T) {
	poly, outer, inner := openQuantifier(t)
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
}

func TestNestedQuantifierInstantiation(t *testing.T) {
	poly, outer, _ := openQuantifier(t)
	outerFn, _ := Callable([]Parameter{{Type: poly}}, outer)
	closed, err := Quantify([]*Type{outer}, outerFn)
	if err != nil {
		t.Fatal(err)
	}
	if !Concrete(closed) {
		t.Fatal("nested rank type is not closed")
	}
	opened := Instantiate(closed)
	innerPoly := opened.Parameters()[0].Type
	if innerPoly.Kind() != Quantified {
		t.Fatal("instantiation erased an inner quantifier")
	}
	if len(FreeVariables(innerPoly)) != 1 {
		t.Fatal("wrong inner free variable count")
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

