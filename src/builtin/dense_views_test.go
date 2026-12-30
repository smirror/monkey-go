package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func tensorFixture(t *testing.T) *object.Tensor {
	t.Helper()
	v, ok := object.NewTensor([]int{1, 3}, ints(1, 2, 3).Elements)
	if !ok {
		t.Fatal("invalid fixture")
	}
	return v
}
func TestDenseViewBuiltins(t *testing.T) {
	v := tensorFixture(t)
	assertValue(t, DenseRank(v), object.INTEGER_OBJ, "2")
	assertValue(t, DenseSliceAxis(v, intIndex(1), intIndex(1), intIndex(3)), object.TENSOR_OBJ, "Tensor(shape=[1 2], values=[2, 3])")
	assertValue(t, MatrixTranspose(v, ints(1, 0)), object.TENSOR_OBJ, "Tensor(shape=[3 1], values=[1, 2, 3])")
	assertValue(t, TensorBroadcastTo(v, ints(2, 3)), object.RESULT_OBJ, "Ok(Tensor(shape=[2 3], values=[1, 2, 3, 1, 2, 3]))")
	matrix, _ := object.NewMatrix(1, 3, ints(1, 2, 3).Elements)
	assertValue(t, DenseRank(matrix), object.INTEGER_OBJ, "2")
	assertValue(t, DenseSliceAxis(matrix, intIndex(1), intIndex(0), intIndex(2)), object.MATRIX_OBJ, "[1, 2;]")
}
func TestDenseViewBuiltinRejections(t *testing.T) {
	v := tensorFixture(t)
	assertError(t, DenseRank(intIndex(0)), "rank requires Array, Matrix or Tensor")
	assertError(t, DenseSize(intIndex(0)), "size requires Array, Matrix or Tensor")
	assertError(t, DenseSliceAxis(v), "sliceAxis requires axis, start and stop")
	assertError(t, DenseSliceAxis(v, stringValue("bad"), intIndex(0), intIndex(1)), "sliceAxis requires integer axis and bounds")
	assertError(t, DenseSliceAxis(v, intIndex(9), intIndex(0), intIndex(1)), "sliceAxis axis out of range")
	assertValue(t, DenseSliceAxis(ints(1), intIndex(0), intIndex(0), intIndex(1)), object.ARRAY_OBJ, "[1]")
	assertError(t, MatrixTranspose(v), "Tensor.transpose requires one axis permutation")
	assertError(t, MatrixTranspose(v, stringValue("bad")), "axis permutation must be an array of integers")
	assertError(t, MatrixTranspose(v, ints(0, 0)), "invalid tensor axis permutation")
	assertError(t, TensorBroadcastTo(v), "broadcastTo requires Tensor and shape")
	assertValue(t, TensorBroadcastTo(ints(1), ints(2)), object.RESULT_OBJ, "Ok(Tensor(shape=[2], values=[1, 1]))")
	assertError(t, TensorBroadcastTo(v, stringValue("bad")), "shape must be an array of integers")
	assertValue(t, TensorBroadcastTo(v, ints(-1, 3)), object.RESULT_OBJ, "Err(invalid tensor dimension)")
	assertValue(t, TensorBroadcastTo(v, ints(2, 4)), object.RESULT_OBJ, "Err(tensor broadcast shape mismatch, overflow or allocation limit)")
}
func TestTensorMapLogicalValues(t *testing.T) {
	base := tensorFixture(t)
	v, _ := base.BroadcastTo([]int{2, 3}, 100)
	var visited []object.Object
	callback := testCallback(func(args ...object.Object) object.Object {
		visited = append(visited, args[0])
		return intIndex(args[0].(*object.Integer).Value * 2)
	})
	assertValue(t, Map(resolveTestCallback, v, callback), object.TENSOR_OBJ, "Tensor(shape=[2 3], values=[2, 4, 6, 2, 4, 6])")
	assertValue(t, &object.Array{Elements: visited}, object.ARRAY_OBJ, "[1, 2, 3, 1, 2, 3]")
	assertError(t, Map(resolveTestCallback, v, intIndex(1)), "invalid callback")
}
func TestTensorMapStopsOnError(t *testing.T) {
	v := tensorFixture(t)
	calls := 0
	failure := runtimeError("failed")
	callback := testCallback(func(...object.Object) object.Object { calls++; return failure })
	if got := Map(resolveTestCallback, v, callback); got != failure || calls != 1 {
		t.Fatal("did not propagate callback failure")
	}
	empty, _ := v.SliceAxis(1, 0, 0)
	assertValue(t, Map(resolveTestCallback, empty, callback), object.TENSOR_OBJ, "Tensor(shape=[1 0], values=[])")
	if calls != 1 {
		t.Fatal("callback on empty tensor")
	}
}

func TestDenseSizeAndArrayRank(t *testing.T) {
	assertValue(t, DenseRank(ints(1, 2)), object.INTEGER_OBJ, "1")
	assertValue(t, DenseSize(ints(1, 2)), object.INTEGER_OBJ, "2")
	m, _ := object.NewMatrix(1, 3, ints(1, 2, 3).Elements)
	assertValue(t, DenseSize(m), object.INTEGER_OBJ, "3")
	assertValue(t, DenseSize(tensorFixture(t)), object.INTEGER_OBJ, "3")
	empty, _ := object.NewMatrix(0, 3, nil)
	assertValue(t, DenseSize(empty), object.INTEGER_OBJ, "0")
	scalar, _ := object.NewTensor(nil, ints(42).Elements)
	assertValue(t, DenseSize(scalar), object.INTEGER_OBJ, "1")
}
