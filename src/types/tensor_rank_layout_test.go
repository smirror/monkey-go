package types

import "testing"

func tensorBoxPattern(t *testing.T) func(*Type, int) *Type {
	t.Helper()
	v := FreshVariable()
	box, err := NewGenericStruct("TensorBox", []*Type{v}, []Field{{Name: "value", Type: v}})
	if err != nil {
		t.Fatal(err)
	}
	return func(element *Type, rank int) *Type {
		t.Helper()
		out, err := box.Apply(fixedRank(t, element, rank))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
}

func TestFixedTensorReceiverPatternKeys(t *testing.T) {
	wrap := tensorBoxPattern(t)
	a, b, c := wrap(FreshVariable(), 3), wrap(FreshVariable(), 3), wrap(FreshVariable(), 4)
	if MethodReceiverKey(a) != MethodReceiverKey(b) {
		t.Fatal("binder spelling changed key")
	}
	if MethodReceiverKey(a) == MethodReceiverKey(c) {
		t.Fatal("rank erased from key")
	}
	if ReceiverTemplatesOverlap(a, c) {
		t.Fatal("different ranks overlap")
	}
	if !ReceiverTemplatesOverlap(a, b) {
		t.Fatal("same rank patterns disjoint")
	}
}

func TestFixedTensorReceiverPatternBindings(t *testing.T) {
	wrap := tensorBoxPattern(t)
	v := FreshVariable()
	pattern := wrap(v, 3)
	sub, ok := ReceiverArguments(pattern, wrap(I64, 3))
	if !ok || !Equal(sub[v.ID()], I64) {
		t.Fatal("receiver matching lost element binding")
	}
	if _, ok := ReceiverArguments(pattern, wrap(I64, 4)); ok {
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
