package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestSequenceShapeTransforms(t *testing.T) {
	m, _ := object.NewMatrix(2, 2, ints(1, 2, 3, 4).Elements)
	assertValue(t, TensorReshape(m, ints(4)), object.RESULT_OBJ, "Ok(Tensor(shape=[4], values=[1, 2, 3, 4]))")
	assertValue(t, TensorReshape(ints(1, 2), ints(2, 1)), object.RESULT_OBJ, "Ok(Tensor(shape=[2 1], values=[1, 2]))")
	assertValue(t, TensorBroadcastTo(ints(1, 2), ints(2, 2)), object.RESULT_OBJ, "Ok(Tensor(shape=[2 2], values=[1, 2, 1, 2]))")
	assertValue(t, DenseSliceAxis(ints(1, 2), intIndex(-1), intIndex(1), intIndex(2)), object.ARRAY_OBJ, "[2]")
	assertError(t, DenseSliceAxis(ints(1, 2), intIndex(1), intIndex(0), intIndex(2)), "sliceAxis axis out of range")
	assertError(t, TensorReshape(intIndex(1), ints(1)), "reshape requires TENSOR")
}
