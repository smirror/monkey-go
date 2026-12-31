package typecheck_test

import "testing"

func TestShapeLiteralRankInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Tensor.zeros<i64>([])", "Tensor<i64,0>"},
		{"Tensor.zeros<i64>([3])", "Array<i64>"},
		{"Tensor.zeros<i64>([2,3])", "Matrix<i64>"},
		{"Tensor.zeros<i64>([2,3,4])", "Tensor<i64,3>"},
		{"let s=[2,3]; Tensor.zeros<i64>(s)", "Tensor<i64>"},
		{"[1,2;3,4].reshape([4])", "Result<Array<i64>,String>"},
		{"[1,2].broadcastTo([2,2])", "Result<Matrix<i64>,String>"},
		{"let s=[2,2]; [1,2].broadcastTo(s)", "Result<Tensor<i64>,String>"},
		{"[1,2].sliceAxis(0,0,1)", "Array<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
