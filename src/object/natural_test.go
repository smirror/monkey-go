package object

import (
	"monkey-go/src/types"
	"testing"
)

func shapedRecordLayout(t *testing.T, rank int) *types.Type {
	t.Helper()
	var group types.GenericNominalGroup
	var solver types.Solver
	n := solver.NewRigidNatural("N")
	family, err := group.Reserve("Empty", types.Struct, []*types.Type{n})
	if err != nil {
		t.Fatal(err)
	}
	seq, err := types.FixedTensor(types.I64, rank)
	if err != nil {
		t.Fatal(err)
	}
	axes := make([]*types.Type, rank)
	for i := range axes {
		axes[i] = n
	}
	fields := []types.Field{{Name: "data", Type: seq}}
	if err := group.DefineShapedStruct(family, fields, map[int][]*types.Type{0: axes}); err != nil {
		t.Fatal(err)
	}
	if err := group.Seal(); err != nil {
		t.Fatal(err)
	}
	layout, err := family.Apply(types.NaturalLiteral(0))
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestNaturalRecordConstructionAndReplacement(t *testing.T) {
	matrix, _ := NewMatrix(0, 0, nil)
	wrongMatrix, _ := NewMatrix(0, 1, nil)
	tensor, _ := NewTensor([]int{0, 0, 0}, nil)
	wrongTensor, _ := NewTensor([]int{0, 1, 0}, nil)
	for _, tc := range []struct {
		rank      int
		good, bad Object
	}{
		{1, &Array{}, &Array{Elements: []Object{&Integer{}}}},
		{2, matrix, wrongMatrix},
		{3, tensor, wrongTensor},
	} {
		layout := shapedRecordLayout(t, tc.rank)
		record := testRecord(t, layout, tc.good)
		if _, ok := NewRecord(layout, []Object{tc.bad}); ok {
			t.Errorf("rank %d: accepted wrong shape", tc.rank)
		}
		if _, ok := record.With("data", tc.bad); ok {
			t.Errorf("rank %d: replaced with wrong shape", tc.rank)
		}
		if _, ok := record.With("data", &Integer{}); ok {
			t.Error("expected dense sequence")
		}
		if got, _ := record.Get("data"); got != tc.good {
			t.Error("failed replacement changed field")
		}
	}
}
