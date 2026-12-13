package types

import "testing"

func fixedRank(t *testing.T, element *Type, rank int) *Type {
	t.Helper()
	result, err := FixedTensor(element, rank)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFixedTensorIdentity(t *testing.T) {
	dynamic := applied(t, Tensor, I64)
	for _, rank := range []int{0, 1, 2, 3, 64} {
		descriptor := fixedRank(t, I64, rank)
		got, known := descriptor.SequenceRank()
		if !known || got != rank || len(descriptor.Arguments()) != 1 {
			t.Fatalf("rank %d lost: %v", rank, descriptor)
		}
		if Equal(descriptor, dynamic) || Assignable(dynamic, descriptor) {
			t.Fatal("dynamic Tensor conflated with fixed rank")
		}
		if Equal(descriptor, fixedRank(t, I64, rank+1)) {
			t.Fatal("different ranks have the same identity")
		}
	}
	if !Equal(fixedRank(t, I64, 1), applied(t, Array, I64)) ||
		!Equal(fixedRank(t, I64, 2), applied(t, Matrix, I64)) {
		t.Fatal("rank 1/2 alias identity changed")
	}
	if _, known := dynamic.SequenceRank(); known {
		t.Fatal("dynamic Tensor has a static rank")
	}
	if _, known := I64.SequenceRank(); known {
		t.Fatal("scalar reported as a sequence")
	}
	if _, err := FixedTensor(I64, -1); err == nil {
		t.Fatal("negative rank accepted")
	}
	if _, err := FixedTensor(nil, 3); err == nil {
		t.Fatal("invalid element accepted")
	}
}

func TestFixedTensorSubstitutionAndUnification(t *testing.T) {
	v := FreshVariable()
	abstract := fixedRank(t, v, 3)
	concrete := fixedRank(t, I64, 3)
	if !Equal(Substitute(abstract, map[ID]*Type{v.ID(): I64}), concrete) {
		t.Fatal("substitution erased rank")
	}
	var solver Solver
	if err := solver.Unify(abstract, fixedRank(t, I64, 4)); err == nil {
		t.Fatal("unification erased differing ranks")
	}
	if !Equal(solver.Resolve(v), v) {
		t.Fatal("failed unification changed bindings")
	}
	if err := solver.Unify(abstract, applied(t, Tensor, I64)); err == nil {
		t.Fatal("unification erased dynamic/fixed distinction")
	}
	if err := solver.Unify(abstract, concrete); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(abstract), concrete) {
		t.Fatal("solver reconstruction erased rank")
	}
	nested := applied(t, Option, abstract)
	if !Equal(solver.Resolve(nested), applied(t, Option, concrete)) {
		t.Fatal("nested rank lost")
	}
	if len(joined(t, concrete, fixedRank(t, I64, 4)).Arguments()) != 2 {
		t.Fatal("union collapsed different ranks")
	}
}

func TestFixedTensorQuantifiedIdentity(t *testing.T) {
	makePoly := func(rank int) *Type {
		v := FreshVariable()
		inner := fixedRank(t, v, rank)
		fn := callable(t, []Parameter{{Type: inner}}, inner)
		poly, err := Quantify([]*Type{v}, fn)
		if err != nil {
			t.Fatal(err)
		}
		return poly
	}
	a, b, c := makePoly(3), makePoly(3), makePoly(4)
	if !Equal(a, b) || Equal(a, c) {
		t.Fatal("alpha canonical identity does not preserve rank")
	}
	instance := callable(t, []Parameter{{Type: fixedRank(t, I64, 3)}}, fixedRank(t, I64, 3))
	if _, err := BindSpecialization(a, instance); err != nil {
		t.Fatal(err)
	}
	if _, err := BindSpecialization(c, instance); err == nil {
		t.Fatal("specialization accepted wrong rank")
	}
}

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
