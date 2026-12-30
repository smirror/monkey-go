package typecheck_test

import "testing"

func TestCoordinateFormsTypes(t *testing.T) {
	for _, source := range []string{
		"[42].get([0])",
		"let coords=[0]; [42].get(coords)",
		"[1,2;3,4].get([1,0])",
		"let coords=[0]; [1;2].get(coords)",
		"let d:Tensor<i64>=[1;2]; d.get(0,0)",
		"let d:Tensor<i64>=[1;2]; d.get(0,0,0)",
	} {
		checkType(t, source, "Option<i64>")
	}
	checkType(t, "[1,2].transpose([0])", "Array<i64>")
	checkType(t, "[1;2].transpose([1,0])", "Matrix<i64>")
}

func TestCoordinateFormsRejections(t *testing.T) {
	reject(t, "[1;2].get([0])", "exactly two coordinates")
	reject(t, "[1].get([0,1])", "requires exactly 1 coordinates")
	reject(t, "let coords=[true]; [1].get(coords)", "cannot assign")
	reject(t, "let d:Tensor<i64>=[1;2]; d.get(0,true)", "cannot assign")
	reject(t, "[1,2].transpose()", "wrong number of arguments")
	reject(t, "(1).transpose([0])", "requires Array, Matrix or Tensor")
}
