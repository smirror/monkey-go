package typecheck_test

import "testing"

func TestDenseViewTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2;3,4].rank()", "i64"},
		{"[1,2].rank()", "i64"},
		{"[1,2].size()", "i64"},
		{"[1,2;3,4].size()", "i64"},
		{"let d:Tensor<i64>=[1;]; d.size()", "i64"},
		{"[1,2;3,4].sliceAxis(1,0,1)", "Matrix<i64>"},
		{"let d:Tensor<i64>=[1,2;3,4]; d.transpose([1,0])", "Tensor<i64>"},
		{"let d:Tensor<i64>=[1,2;]; d.broadcastTo([3,2])", "Result<Matrix<i64>,String>"},
		{"let d:Tensor<i64>=[1,2;]; d.map(fn(x){string(x)})", "Tensor<String>"},
		{"fn f<T>(x:Tensor<T>)->Tensor<T>{x.sliceAxis(0,0,1)};f([1;])", "Tensor<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestDenseViewTypeRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2;].transpose([true])", "cannot assign"},
		{"let d:Tensor<i64>=[1,2;]; d.transpose()", "wrong number of arguments"},
		{"let d:Tensor<i64>=[1,2;]; d.transpose([true])", "cannot assign"},
		{"[1,2;].sliceAxis(true,0,1)", "cannot assign"},
		{"[1,2;].broadcastTo([true])", "cannot assign"},
		{`"hello".rank()`, "requires Array, Matrix or Tensor"},
		{`"hello".size()`, "requires Array, Matrix or Tensor"},
		{"let d:Tensor<i64>=[1,2;]; d.broadcastTo([true])", "cannot assign"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
