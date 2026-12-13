package types

import "testing"

func TestFixedTensorReceiverPatterns(t *testing.T) {
	v, w := FreshVariable(), FreshVariable()
	box, err := NewGenericStruct("TensorBox", []*Type{v}, []Field{{Name: "value", Type: v}})
	if err != nil {
		t.Fatal(err)
	}
	wrap := func(element *Type, rank int) *Type {
		out, err := box.Apply(fixedRank(t, element, rank))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	a, b, c := wrap(v, 3), wrap(w, 3), wrap(w, 4)
	if MethodReceiverKey(a) != MethodReceiverKey(b) || MethodReceiverKey(a) == MethodReceiverKey(c) {
		t.Fatal("receiver key erased rank or binder independence")
	}
	if ReceiverTemplatesOverlap(a, c) || !ReceiverTemplatesOverlap(a, b) {
		t.Fatal("incorrect rank overlap")
	}
	sub, ok := ReceiverArguments(a, wrap(I64, 3))
	if !ok || !Equal(sub[v.ID()], I64) {
		t.Fatal("receiver matching lost element binding")
	}
	if _, ok := ReceiverArguments(a, wrap(I64, 4)); ok {
		t.Fatal("receiver matching erased rank")
	}
}

func TestRankZeroRecursiveInhabitance(t *testing.T) {
	for _, rank := range []int{0, 3} {
		var group NominalGroup
		node, err := group.Reserve("Node", Struct)
		if err != nil {
			t.Fatal(err)
		}
		if err := group.DefineStruct(node, []Field{{Name: "children", Type: fixedRank(t, node, rank)}}); err != nil {
			t.Fatal(err)
		}
		if err := group.Seal(); (err == nil) != (rank == 3) {
			t.Fatalf("unexpected recursive layout for rank %d: %v", rank, err)
		}
	}
}
