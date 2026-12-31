package types

import "testing"

func TestRegularRecursiveGenericLayout(t *testing.T) {
	var group GenericNominalGroup
	v := FreshVariable()
	n, err := group.Reserve("List", Enum, []*Type{v})
	if err != nil {
		t.Fatal(err)
	}
	self, _ := n.Apply(v)
	if err = group.DefineEnum(n, []Variant{{Name: "Nil"}, {Name: "Cons", Payload: []*Type{v, self}}}); err != nil {
		t.Fatal(err)
	}
	if err = group.Seal(); err != nil {
		t.Fatal(err)
	}
	x, _ := n.Apply(I64)
	y, _ := n.Apply(Text)
	for i := 0; i < 100; i++ {
		_, payload, ok := x.VariantIndex("Cons")
		if !ok || !Equal(payload[0], I64) || !Equal(payload[1], x) || Equal(payload[1], y) {
			t.Fatal("lost recursive specialization identity")
		}
		x = payload[1]
	}
	var solver Solver
	if err := solver.Unify(self, x); err != nil || !Equal(solver.Resolve(self), x) {
		t.Fatal("cannot resolve regular recursive instance", err)
	}
	if err = group.DefineEnum(n, []Variant{{Name: "Changed"}}); err == nil {
		t.Fatal("sealed group mutated")
	}
}

func TestRecursiveGenericGroupRejectsGrowthBeforeLayout(t *testing.T) {
	for _, grow := range []bool{false, true} {
		var group GenericNominalGroup
		v := FreshVariable()
		n, _ := group.Reserve("Bad", Struct, []*Type{v})
		arg := v
		if grow {
			arg, _ = Apply(Array, v)
		}
		self, _ := n.Apply(arg)
		if grow {
			self, _ = Apply(Option, self)
		}
		if err := group.DefineStruct(n, []Field{{Name: "next", Type: self}}); err != nil {
			t.Fatal(err)
		}
		if err := group.Seal(); err == nil {
			t.Fatal("invalid recursive generic accepted")
		}
	}
}
