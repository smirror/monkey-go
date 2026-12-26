package bytecode

import (
	"monkey-go/src/types"
	"testing"
)

func TestSequenceOperands(t *testing.T) {
	array, _ := types.Apply(types.Array, types.I64)
	dynamic, _ := types.Apply(types.Tensor, types.I64)
	option, _ := types.Apply(types.Option, dynamic)
	result, _ := types.Apply(types.Result, array, types.Text)
	p := Program{TypeTargets: []*types.Type{array, option, result, types.I64}}
	for _, name := range sequenceOps {
		idx, specific := map[string]uint32{"zeros": 0, "dense_sum": 0, "narrow": 0, "widen": 1}[name]
		if !specific {
			idx = 2
		}
		op, ok := SequenceOperand(name, idx)
		if !ok {
			t.Fatal(name)
		}
		got, target, err := p.SequenceOperation(op)
		if err != nil {
			t.Fatal(err)
		}
		if got != name || target != p.TypeTargets[idx] {
			t.Fatal(name, got, target)
		}
		bad, _ := SequenceOperand(name, 3)
		if p.validateOperand(Instruction{Sequence, bad}, 0, 2) == nil {
			t.Fatalf("%s accepted scalar target", name)
		}
	}
}

func TestInvalidSequenceOperands(t *testing.T) {
	p := Program{}
	for _, inst := range []Instruction{
		{Sequence, 255}, {Sequence, 0}, {IndexStart, 0}, {UpdateDense, MaxStack + 1}, {IndexGuard, 0}, {IndexGuard, 2}, {SliceGuard, 0}, {SliceGuard, 2},
	} {
		if p.validateOperand(inst, 0, 2) == nil {
			t.Fatal(inst)
		}
	}
	if _, ok := SequenceOperand("unknown", 0); ok {
		t.Fatal("unknown op")
	}
	if _, ok := SequenceOperand("zeros", MaxSlots); ok {
		t.Fatal("invalid index")
	}
}

func TestOverloadedCollectionArities(t *testing.T) {
	for _, tc := range []struct {
		name  string
		arity uint32
		valid bool
	}{
		{"get", 1, false}, {"get", 2, true}, {"get", 4, true}, {"get", MaxStack + 1, false},
		{"transpose", 1, true}, {"transpose", 2, true}, {"transpose", 3, false},
		{"shape", 3, false}, {"import", 2, false},
	} {
		code, ok := MemberCallOperand(tc.name, tc.arity)
		if ok != tc.valid {
			t.Fatal(tc)
		}
		if !ok {
			continue
		}
		spec, found := CollectionMemberSpec(code)
		if !found || spec.Arity != tc.arity {
			t.Fatal(tc, spec)
		}
	}
	if _, ok := CollectionMemberSpec(2 << 16); ok {
		t.Fatal("iter with excess argument")
	}
}
