package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestFlattenLogicalOrder(t *testing.T) {
	m, _ := object.NewMatrix(2, 2, ints(1, 2, 3, 4).Elements)
	assertValue(t, FlattenSequence(m), object.ARRAY_OBJ, "[1, 2, 3, 4]")
	assertValue(t, FlattenSequence(m.Transpose()), object.ARRAY_OBJ, "[1, 3, 2, 4]")
	scalar, _ := object.NewTensor(nil, ints(42).Elements)
	assertValue(t, FlattenSequence(scalar), object.ARRAY_OBJ, "[42]")
	empty, _ := object.NewTensor([]int{3, 0, 4}, nil)
	assertValue(t, FlattenSequence(empty), object.ARRAY_OBJ, "[]")
	broadcast, _ := scalar.BroadcastTo([]int{2, 2}, 4)
	assertValue(t, FlattenSequence(broadcast), object.ARRAY_OBJ, "[42, 42, 42, 42]")
}
func TestFlattenArrayAndErrors(t *testing.T) {
	a := &object.Array{Elements: []object.Object{ints(1, 2), ints(3)}}
	assertValue(t, FlattenSequence(a), object.ARRAY_OBJ, "[[1, 2], [3]]")
	assertError(t, FlattenSequence(intIndex(1)), "flatten requires Array, Matrix or Tensor")
}
