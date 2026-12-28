package types

import "testing"

func TestNaturalIdentityAndSpecialization(t *testing.T) {
	var solver Solver
	r, c := solver.NewRigidNatural("R"), solver.NewRigidNatural("C")
	family, err := NewGenericStruct("Label", []*Type{r, c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	label := func(a, b *Type) *Type {
		t.Helper()
		layout, err := family.Apply(a, b)
		if err != nil {
			t.Fatal(err)
		}
		return layout
	}
	two, three := NaturalLiteral(2), NaturalLiteral(3)
	a, b := label(two, three), label(three, two)
	if Equal(a, b) || Assignable(a, b) || !Equal(a, label(NaturalLiteral(2), three)) {
		t.Fatal("natural parameters lost nominal identity")
	}
	fn := func(x *Type) *Type { return callable(t, []Parameter{{Type: x}}, x) }
	if SpecializationKey(fn(a), nil) == SpecializationKey(fn(b), nil) || SpecializationKey(fn(I64), a) == SpecializationKey(fn(I64), b) {
		t.Fatal("different dimensions shared a specialization key")
	}
	poly, err := Quantify([]*Type{r, c}, fn(label(r, c)))
	if err != nil {
		t.Fatal(err)
	}
	x, y := solver.NewRigidNatural("X"), solver.NewRigidNatural("Y")
	renamed, err := Quantify([]*Type{x, y}, fn(label(x, y)))
	if err != nil || !Equal(poly, renamed) {
		t.Fatal("lost alpha equivalence", err)
	}
	sub, err := BindSpecialization(poly, fn(a))
	if err != nil || !Equal(sub[r.ID()], two) || !Equal(sub[c.ID()], three) {
		t.Fatal(sub, err)
	}
	if _, err := BindSpecialization(poly, callable(t, []Parameter{{Type: a}}, b)); err == nil {
		t.Fatal("specialization changed axes")
	}
	if err := solver.Unify(Instantiate(poly), fn(b)); err != nil {
		t.Fatal(err)
	}
}

func TestNaturalSortAndUnificationRollback(t *testing.T) {
	var solver Solver
	n := solver.NewRigidNatural("N")
	v := FreshArgument(n)
	if NaturalLiteral(-1) != nil || solver.Unify(n, NaturalLiteral(1)) == nil || solver.Unify(v, I64) == nil || solver.Unify(FreshVariable(), NaturalLiteral(0)) == nil {
		t.Fatal("natural sort or rigidity lost")
	}
	family, err := NewGenericStruct("Square", []*Type{n, solver.NewRigidNatural("M")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := family.Apply(I64, I64); err == nil {
		t.Fatal("accepted type as dimension")
	}
	open, _ := family.Apply(v, v)
	wrong, _ := family.Apply(NaturalLiteral(2), NaturalLiteral(3))
	if solver.Unify(open, wrong) == nil || !Equal(solver.Resolve(v), v) {
		t.Fatal("failed dimension unification leaked a binding")
	}
}
