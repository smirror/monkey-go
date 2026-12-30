package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestSequenceCoordinateLookup(t *testing.T) {
	m, _ := object.NewMatrix(2, 2, ints(1, 2, 3, 4).Elements)
	v := m.ToTensor()
	for _, tc := range []struct {
		args []object.Object
		want string
	}{
		{[]object.Object{ints(42), ints(0)}, "Some(42)"},
		{[]object.Object{ints(42), ints(-2)}, "None"},
		{[]object.Object{ints(42), ints()}, "None"},
		{[]object.Object{m, ints(1, -1)}, "Some(4)"},
		{[]object.Object{m, ints(0)}, "None"},
		{[]object.Object{m, intIndex(2), intIndex(0)}, "None"},
		{[]object.Object{v, intIndex(1), intIndex(0)}, "Some(3)"},
		{[]object.Object{v, ints(0, 1)}, "Some(2)"},
		{[]object.Object{v, intIndex(0)}, "None"},
	} {
		assertValue(t, Get(tc.args...), object.OPTION_OBJ, tc.want)
	}
}

func TestSequenceCoordinateInvalidValues(t *testing.T) {
	m, _ := object.NewMatrix(1, 1, ints(42).Elements)
	for _, args := range [][]object.Object{
		{m, intIndex(0), stringValue("bad")},
		{m, &object.Array{Elements: []object.Object{stringValue("bad")}}},
	} {
		assertError(t, Get(args...), "sequence coordinates must be INTEGER or an array of integers")
	}
}

func TestSequenceExplicitTranspose(t *testing.T) {
	m, _ := object.NewMatrix(2, 2, ints(1, 2, 3, 4).Elements)
	assertValue(t, MatrixTranspose(ints(1, 2), ints(0)), object.ARRAY_OBJ, "[1, 2]")
	assertValue(t, MatrixTranspose(ints(1, 2), ints(-1)), object.ARRAY_OBJ, "[1, 2]")
	assertValue(t, MatrixTranspose(m, ints(1, 0)), object.MATRIX_OBJ, "[1, 3; 2, 4]")
	assertValue(t, MatrixTranspose(m, ints(0, 1)), object.MATRIX_OBJ, "[1, 2; 3, 4]")
	assertError(t, MatrixTranspose(ints(1), ints(0, 1)), "invalid tensor axis permutation")
	assertError(t, MatrixTranspose(ints(1), ints(1)), "invalid tensor axis permutation")
	assertError(t, MatrixTranspose(ints(1), stringValue("bad")), "axis permutation must be an array of integers")
	assertError(t, MatrixTranspose(m, ints(0, 0)), "invalid tensor axis permutation")
}
