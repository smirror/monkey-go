package types

import "testing"

func TestNominalInstantiationIdentityAndSubstitution(t *testing.T) {
	x := FreshVariable()
	d, err := NewGenericStruct("Box", []*Type{x}, []Field{{Name: "value", Type: x}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := d.Apply(I64)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := d.Apply(I64)
	s, _ := d.Apply(Text)
	if !Equal(a, b) || Equal(a, s) || Assignable(a, s) || !Concrete(a) {
		t.Fatal("invalid application identity")
	}
	other, _ := NewGenericStruct("Box", []*Type{x}, []Field{{Name: "value", Type: x}})
	otherI64, _ := other.Apply(I64)
	if Equal(a, otherI64) {
		t.Fatal("different declarations unified")
	}
	_, field, ok := a.FieldIndex("value")
	if !ok || !Equal(field, I64) {
		t.Fatal("field substitution lost")
	}
	v := FreshVariable()
	open, _ := d.Apply(v)
	if Concrete(open) || FreeVariables(open)[v.ID()] == nil {
		t.Fatal("missing type argument variable")
	}
	var solver Solver
	if err := solver.Unify(open, a); err != nil || !Equal(solver.Resolve(open), a) {
		t.Fatal("cannot unify same family", err)
	}
	if err := solver.Unify(open, otherI64); err == nil {
		t.Fatal("unified distinct declarations")
	}
	if !Equal(Substitute(open, map[ID]*Type{v.ID(): Text}), s) {
		t.Fatal("nominal substitution lost")
	}
	w := FreshVariable()
	p, _ := d.Apply(w)
	f, _ := Callable([]Parameter{{Type: open}}, v)
	g, _ := Callable([]Parameter{{Type: p}}, w)
	fq, _ := Quantify([]*Type{v}, f)
	gq, _ := Quantify([]*Type{w}, g)
	if !Equal(fq, gq) {
		t.Fatal("generic applications lost alpha equivalence")
	}
	if _, err := d.Apply(I64, Text); err == nil {
		t.Fatal("wrong arity accepted")
	}
	if _, err := NewGenericStruct("Bad", []*Type{x}, []Field{{Name: "v", Type: v}}); err == nil {
		t.Fatal("free field type accepted")
	}
}

func TestNominalEnumAndPhantomArguments(t *testing.T) {
	x := FreshVariable()
	d, err := NewGenericEnum("Choice", []*Type{x}, []Variant{{Name: "Empty"}, {Name: "Value", Payload: []*Type{x}}})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := d.Apply(I64)
	b, _ := d.Apply(Text)
	if Equal(a, b) {
		t.Fatal("enum application identity lost")
	}
	_, payload, ok := b.VariantIndex("Value")
	if !ok || len(payload) != 1 || !Equal(payload[0], Text) {
		t.Fatal("payload substitution lost")
	}
	phantom, _ := NewGenericStruct("Marker", []*Type{x}, nil)
	p, _ := phantom.Apply(I64)
	q, _ := phantom.Apply(Text)
	if Equal(p, q) {
		t.Fatal("phantom parameter lost identity")
	}
}
