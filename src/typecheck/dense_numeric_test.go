package typecheck_test

import "testing"

func TestDenseNumericTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2;3,4].sum(0)", "Array<i64>"},
		{"[1,2;3,4].min(1)", "Result<Array<i64>,String>"},
		{"let d:Tensor<i64>=[1,2;3,4]; d.max(-1)", "Result<Tensor<i64>,String>"},
		{"[1,2].sum(0)", "Tensor<i64,0>"},
		{"[1,2].add([3,4])", "Result<Array<i64>,String>"},
		{"[1,2;3,4].add([3,4])", "Result<Matrix<i64>,String>"},
		{"[1,2].matmul([3,4])", "Result<Tensor<i64,0>,String>"},
		{"[1,2].matmul([3;4])", "Result<Array<i64>,String>"},
		{"Tensor.zeros<i64>([2,2,3]).matmul(Tensor.zeros<i64>([2,3,4]))", "Result<Tensor<i64,3>,String>"},
		{"[1,2;3,4].matmul([5,6;7,8])", "Result<Matrix<i64>,String>"},
		{"let d:Tensor<i64>=[1,2;]; d.matmul([1;2])", "Result<Tensor<i64>,String>"},
		{"Tensor.zeros<f32>([0,2]).sum(0)", "Array<f32>"},
		{"Tensor.zeros<u8>([2]).add(Tensor.zeros<u8>([1]))", "Result<Array<u8>,String>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestDenseNumericTypeErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[true;].sum(0)", "concrete primitive numeric"},
		{"[1,2;].sum(true)", "cannot assign"},
		{"[1,2;].matmul([1.0;2.0])", "cannot assign"},
		{"[1,2;].add([true;])", "cannot assign"},
		{"Tensor.zeros<i64>([]).matmul([3,4])", "nonzero operand ranks"},
		{"fn f<T>(x:Tensor<T>){x.sum(0)}", "concrete primitive numeric"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
