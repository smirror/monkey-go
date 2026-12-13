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
		assertStaticRank(t, descriptor, rank)
		if Equal(descriptor, dynamic) || Assignable(dynamic, descriptor) {
			t.Fatal("dynamic Tensor conflated with fixed rank")
		}
		if Equal(descriptor, fixedRank(t, I64, rank+1)) {
			t.Fatal("different ranks have the same identity")
		}
	}
}

func assertStaticRank(t *testing.T, descriptor *Type, rank int) {
	t.Helper()
	got, known := descriptor.SequenceRank()
	if !known || got != rank {
		t.Fatalf("rank %d lost: %v", rank, descriptor)
	}
	if len(descriptor.Arguments()) != 1 {
		t.Fatal("rank became a type argument")
	}
}

func TestFixedTensorAliases(t *testing.T) {
	for rank, kind := range map[int]Kind{1: Array, 2: Matrix} {
		if !Equal(fixedRank(t, I64, rank), applied(t, kind, I64)) {
			t.Fatal("rank 1/2 alias identity changed")
		}
	}
}

func TestUnknownSequenceRank(t *testing.T) {
	for _, descriptor := range []*Type{applied(t, Tensor, I64), I64} {
		if _, known := descriptor.SequenceRank(); known {
			t.Fatalf("unexpected known rank for %v", descriptor)
		}
	}
}

func TestInvalidFixedTensor(t *testing.T) {
	if _, err := FixedTensor(I64, -1); err == nil {
		t.Fatal("negative rank accepted")
	}
	if _, err := FixedTensor(nil, 3); err == nil {
		t.Fatal("invalid element accepted")
	}
}

