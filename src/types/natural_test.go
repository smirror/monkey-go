package types

import (
	"slices"
	"testing"
)

func naturalFamily(t *testing.T) *Nominal {
	t.Helper()
	var solver Solver
	r, c := solver.NewRigidNatural("R"), solver.NewRigidNatural("C")
	family, err := NewGenericStruct("Label", []*Type{r, c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return family
}

func naturalLayout(t *testing.T, family *Nominal, args ...*Type) *Type {
	t.Helper()
	layout, err := family.Apply(args...)
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestNaturalIdentityAndSpecialization(t *testing.T) {
	family := naturalFamily(t)
	two, three := NaturalLiteral(2), NaturalLiteral(3)
	a := naturalLayout(t, family, two, three)
	b := naturalLayout(t, family, three, two)
	if Equal(a, b) || Assignable(a, b) {
		t.Fatal("different dimensions shared a nominal identity")
	}
	if !Equal(a, naturalLayout(t, family, NaturalLiteral(2), three)) {
		t.Fatal("identical dimensions lost nominal identity")
	}
	fn := func(x *Type) *Type { return callable(t, []Parameter{{Type: x}}, x) }
	if SpecializationKey(fn(a), nil) == SpecializationKey(fn(b), nil) {
		t.Fatal("different signatures shared a specialization key")
	}
	if SpecializationKey(fn(I64), a) == SpecializationKey(fn(I64), b) {
		t.Fatal("different owners shared a specialization key")
	}
}

func quantifiedLabel(t *testing.T, family *Nominal, r, c *Type) *Type {
	t.Helper()
	label := naturalLayout(t, family, r, c)
	poly, err := Quantify([]*Type{r, c}, callable(t, []Parameter{{Type: label}}, label))
	if err != nil {
		t.Fatal(err)
	}
	return poly
}

func TestNaturalQuantifiedSpecialization(t *testing.T) {
	var solver Solver
	family := naturalFamily(t)
	r, c := family.Parameters()[0], family.Parameters()[1]
	poly := quantifiedLabel(t, family, r, c)
	renamed := quantifiedLabel(t, family, solver.NewRigidNatural("X"), solver.NewRigidNatural("Y"))
	if !Equal(poly, renamed) {
		t.Fatal("lost alpha equivalence")
	}
	two, three := NaturalLiteral(2), NaturalLiteral(3)
	a := naturalLayout(t, family, two, three)
	b := naturalLayout(t, family, three, two)
	fn := func(x *Type) *Type { return callable(t, []Parameter{{Type: x}}, x) }
	sub, err := BindSpecialization(poly, fn(a))
	if err != nil {
		t.Fatal(err)
	}
	if !Equal(sub[r.ID()], two) || !Equal(sub[c.ID()], three) {
		t.Fatal(sub)
	}
	if _, err := BindSpecialization(poly, callable(t, []Parameter{{Type: a}}, b)); err == nil {
		t.Fatal("specialization changed axes")
	}
	if err := solver.Unify(Instantiate(poly), fn(b)); err != nil {
		t.Fatal(err)
	}
}

func TestNaturalSort(t *testing.T) {
	var solver Solver
	n := solver.NewRigidNatural("N")
	if NaturalLiteral(-1) != nil {
		t.Fatal("accepted negative natural")
	}
	if solver.Unify(n, NaturalLiteral(1)) == nil {
		t.Fatal("specialized rigid parameter")
	}
	if solver.Unify(FreshArgument(n), I64) == nil || solver.Unify(FreshVariable(), NaturalLiteral(0)) == nil {
		t.Fatal("unified different sorts")
	}
	if _, err := naturalFamily(t).Apply(I64, I64); err == nil {
		t.Fatal("accepted type as dimension")
	}
}

func TestNaturalUnificationRollback(t *testing.T) {
	var solver Solver
	family := naturalFamily(t)
	v := FreshArgument(family.Parameters()[0])
	open := naturalLayout(t, family, v, v)
	wrong := naturalLayout(t, family, NaturalLiteral(2), NaturalLiteral(3))
	if solver.Unify(open, wrong) == nil || !Equal(solver.Resolve(v), v) {
		t.Fatal("failed dimension unification leaked a binding")
	}
}

func batchFamily(t *testing.T) *Nominal {
	t.Helper()
	var group GenericNominalGroup
	params := naturalFamily(t).Parameters()
	family, err := group.Reserve("Batch", Struct, params)
	if err != nil {
		t.Fatal(err)
	}
	fields := []Field{{Name: "name", Type: Text}, {Name: "data", Type: fixedRank(t, I64, 3)}, {Name: "scalar", Type: fixedRank(t, I64, 0)}}
	shapes := map[int][]*Type{1: {params[1], NaturalLiteral(1), params[0]}, 2: {}}
	if err := group.DefineShapedStruct(family, fields, shapes); err != nil {
		t.Fatal(err)
	}
	if err := group.Seal(); err != nil {
		t.Fatal(err)
	}
	if err := group.DefineShapedStruct(family, fields, shapes); err == nil {
		t.Fatal("redefined sealed family")
	}
	shapes[1][1] = NaturalLiteral(99)
	return family
}

func TestNaturalShapeBinding(t *testing.T) {
	family := batchFamily(t)
	open := naturalLayout(t, family, family.Parameters()...)
	if open.FieldShape(1) != nil {
		t.Fatal("open template reported concrete dimensions")
	}
	layout := naturalLayout(t, family, NaturalLiteral(0), NaturalLiteral(65))
	if I64.FieldShape(0) != nil {
		t.Fatal("non-record reported a field shape")
	}
	if layout.FieldShape(0) != nil || layout.FieldShape(2) == nil {
		t.Fatal("confused scalar shape with unconstrained field")
	}
	if got := layout.FieldShape(1); !slices.Equal(got, []int64{65, 1, 0}) {
		t.Fatal(got)
	}
}

func TestNaturalShapeDeclarationErrors(t *testing.T) {
	var solver Solver
	n := solver.NewRigidNatural("N")
	vector := applied(t, Array, I64)
	for _, tc := range []struct {
		name   string
		field  Field
		shapes map[int][]*Type
	}{
		{"missing", Field{"v", vector}, nil},
		{"extra", Field{"v", I64}, map[int][]*Type{1: {n}}},
		{"scalar", Field{"v", I64}, map[int][]*Type{0: {n}}},
		{"dynamic", Field{"v", applied(t, Tensor, I64)}, nil},
		{"rank", Field{"v", vector}, map[int][]*Type{0: {n, n}}},
		{"foreign binder", Field{"v", vector}, map[int][]*Type{0: {solver.NewRigidNatural("N")}}},
		{"invalid field", Field{"", vector}, map[int][]*Type{0: {n}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var group GenericNominalGroup
			family, err := group.Reserve("Vec", Struct, []*Type{n})
			if err != nil {
				t.Fatal(err)
			}
			if err := group.DefineShapedStruct(family, []Field{tc.field}, tc.shapes); err == nil {
				t.Fatal("invalid declaration accepted")
			}
		})
	}
}

func TestNaturalNotAValueType(t *testing.T) {
	var solver Solver
	for _, arg := range []*Type{NaturalLiteral(2), solver.NewRigidNatural("N")} {
		if _, err := FixedTensor(arg, 3); err == nil {
			t.Fatal("natural accepted as tensor element")
		}
		if _, err := Callable([]Parameter{{Type: arg}}, I64); err == nil {
			t.Fatal("natural accepted as callable parameter type")
		}
		if _, err := Callable(nil, arg); err == nil {
			t.Fatal("natural accepted as callable result type")
		}
		if _, err := NewGenericEnum("E", []*Type{FreshVariable()}, []Variant{{Name: "V", Payload: []*Type{arg}}}); err == nil {
			t.Fatal("natural accepted as enum payload")
		}
	}
}
