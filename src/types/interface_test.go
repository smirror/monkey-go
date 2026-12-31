package types

import "testing"

func TestIntrinsicImplSignatures(t *testing.T) {
	array, _ := Apply(Array, I64)
	iter, _ := Apply(Iterator, I64)
	rows, _ := NewInterface("Rows", []Requirement{{"iter", callable(t, nil, iter)}})
	sized, _ := NewInterface("Sized", []Requirement{{"len", callable(t, nil, I64)}})
	wrong, _ := NewInterface("Wrong", []Requirement{{"len", callable(t, []Parameter{{Type: I64}}, I64)}})
	for _, tc := range []struct {
		receiver *Type
		contract *Interface
		want     bool
	}{
		{array, rows, true}, {IntRange, rows, true}, {Text, rows, false},
		{array, sized, true}, {Text, sized, true}, {IntRange, sized, false},
		{Text, wrong, false}, {I64, sized, false}, {Bool, rows, false}, {Text, nil, false},
	} {
		if got := ValidIntrinsicImpl(tc.receiver, tc.contract); got != tc.want {
			t.Errorf("unexpected conformance for %v and %v", tc.receiver, tc.contract)
		}
	}
}

func TestModuleIntrinsicImplRequiresPublicContract(t *testing.T) {
	contract, _ := NewInterface("Sized", []Requirement{{"len", callable(t, nil, I64)}})
	exports := map[string]ExportedType{"Count": {Contract: contract}}
	member := ModuleImpl{Receiver: Text, Contract: contract}
	members := ModuleMembers{Impls: []ModuleImpl{member}}
	if _, err := NewModuleNamespaceWithMembers("public", nil, exports, members); err != nil {
		t.Fatal(err)
	}
	if _, err := NewModuleNamespaceWithMembers("private", nil, nil, members); err == nil {
		t.Fatal("private contract escaped")
	}
	members.Impls = append(members.Impls, member)
	if _, err := NewModuleNamespaceWithMembers("duplicate", nil, exports, members); err == nil {
		t.Fatal("duplicate builtin impl accepted")
	}
}

func TestComposedInterfaceIdentity(t *testing.T) {
	sig := callable(t, nil, I64)
	a, _ := NewInterface("Reader", []Requirement{{"read", sig}})
	b, _ := NewInterface("Writer", []Requirement{{"write", sig}})
	alias, err := ComposeInterface("R", a)
	if err != nil || alias.ID() != a.ID() || a.Name() != "Reader" || alias.Components()[0] != a {
		t.Fatal("single-component composition changed the original contract")
	}
	named, err := ComposeInterface("ReadWriter", alias, b, a)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := IntersectInterfaces(b, a)
	if named.DynamicName() != "dyn ReadWriter" || named.ID() != plain.ID() || len(named.Components()) != 2 {
		t.Fatal("composition must preserve the canonical intersection")
	}
	if _, err := ComposeInterface("", a); err == nil {
		t.Fatal("empty composition name")
	}
}

func TestDynamicContractIdentity(t *testing.T) {
	sig := callable(t, nil, I64)
	a, _ := NewInterface("Reader", []Requirement{{"read", sig}})
	b, _ := NewInterface("Writer", []Requirement{{"write", sig}})
	other, _ := NewInterface("Other", []Requirement{{"read", sig}})
	both, err := IntersectDynamicInterfaces(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if both.DynamicName() != "dyn (Reader + Writer)" {
		t.Fatal(both.DynamicName())
	}
	again, err := IntersectDynamicInterfaces(a, b, a)
	if err != nil || !Equal(DynamicInterface(again), DynamicInterface(both)) {
		t.Fatal("order changed dynamic identity")
	}
	if _, err := IntersectDynamicInterfaces(both, other); err == nil {
		t.Fatal("shared dynamic method accepted")
	}
	if _, err := IntersectInterfaces(a, other); err != nil {
		t.Fatal("generic bounds must still allow compatible signatures")
	}
}

func TestInterfaceIdentityAndQuantification(t *testing.T) {
	read := callable(t, nil, I64)
	scale := callable(t, []Parameter{{Type: I64}}, I64)
	a, err := NewInterface("A", []Requirement{{Name: "read", Signature: read}, {Name: "scale", Signature: scale}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewInterface("B", []Requirement{{Name: "scale", Signature: scale}, {Name: "read", Signature: read}})
	if err != nil || a.ID() == b.ID() {
		t.Fatal("nominal interface identity", err)
	}
	small, _ := NewInterface("Small", []Requirement{{Name: "read", Signature: read}})
	if !a.Includes(a) || a.Includes(small) || small.Includes(a) || a.Includes(b) || (*Interface)(nil).Includes(a) {
		t.Fatal("contract inclusion")
	}
	copy := a.Methods()
	copy[0].Name = "wrong"
	if _, ok := a.Method("read"); !ok {
		t.Fatal("contract was mutated")
	}
	var solver Solver
	x := solver.NewConstrainedRigidVariable("X", a)
	y := solver.NewConstrainedRigidVariable("Y", b)
	z := solver.NewConstrainedRigidVariable("Z", small)
	p, _ := Quantify([]*Type{x}, callable(t, []Parameter{{Type: x}}, I64))
	q, _ := Quantify([]*Type{y}, callable(t, []Parameter{{Type: y}}, I64))
	r, _ := Quantify([]*Type{z}, callable(t, []Parameter{{Type: z}}, I64))
	if Equal(p, q) || Equal(p, r) || !Concrete(p) {
		t.Fatal("quantified constraints lost identity")
	}
	body, bindings := InstantiateWithBindings(p)
	fresh := bindings[x.ID()]
	if fresh.ID() == x.ID() || fresh.Constraint() != a || !Equal(body.Parameters()[0].Type, fresh) {
		t.Fatal("instantiation dropped contract")
	}
	for _, invalid := range [][]Requirement{nil, {{Name: "a", Signature: I64}}, {{Name: "a", Signature: read}, {Name: "a", Signature: read}}, {{Name: "a", Signature: callable(t, []Parameter{{Type: I64, ByName: true}}, I64)}}} {
		if _, err := NewInterface("Bad", invalid); err == nil {
			t.Fatal("accepted invalid interface")
		}
	}
}
