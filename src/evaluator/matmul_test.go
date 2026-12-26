package evaluator_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"testing"
)

func TestVectorAndBatchProducts(t *testing.T) {
	const batch = `let z=Tensor.zeros<i64>([2,2,2]);let b=[1,2,3,4,5,6,7,8].reshape([2,2,2]).unwrapOr(z);`
	for _, tc := range []struct{ source, want string }{
		{"[1,2,3].matmul([4,5,6])", "Ok(Tensor(shape=[], values=[32]))"},
		{"[1,2,3].matmul([1,2;3,4;5,6])", "Ok([22, 28])"},
		{"[1,2;3,4;5,6].transpose().matmul([1,2,3])", "Ok([22, 28])"},
		{"[1.5,2.0].matmul([2.0,3.0])", "Ok(Tensor(shape=[], values=[9.0]))"},
		{"Tensor.zeros<u128>([0]).matmul(Tensor.zeros<u128>([0]))", "Ok(Tensor(shape=[], values=[0]))"},
		{"Tensor.zeros<i64>([2,0]).matmul(Tensor.zeros<i64>([0]))", "Ok([0, 0])"},
		{"Tensor.zeros<i64>([0,3,2]).matmul(Tensor.zeros<i64>([0,2,1]))", "Ok(Tensor(shape=[0 3 1], values=[]))"},
		{"Tensor.zeros<i64>([2,1,0]).matmul(Tensor.zeros<i64>([2,0,2]))", "Ok(Tensor(shape=[2 1 2], values=[0, 0, 0, 0]))"},
		{"Tensor.zeros<i64>([9223372036854775807,0]).matmul(Tensor.zeros<i64>([0,2])).isOk()", "false"},
		{"let d:Tensor<i64>=[1,2]; d.matmul([2;3])", "Ok(Tensor(shape=[1], values=[8]))"},
		{"let d:Tensor<i64>=Tensor.zeros<i64>([]); d.matmul([2;3]).isOk()", "false"},
		{batch + "b.matmul(b.transpose([0,2,1]))", "Ok(Tensor(shape=[2 2 2], values=[5, 11, 11, 25, 61, 83, 83, 113]))"},
		{batch + "b.matmul([1,0;0,1]).isOk()", "false"},
		{batch + "b.matmul([1,0;0,1].broadcastTo([2,2,2]).unwrapOr(z))", "Ok(Tensor(shape=[2 2 2], values=[1, 2, 3, 4, 5, 6, 7, 8]))"},
		{"[1,2,3,4].reshape([2,2]).unwrapOr([0,0;0,0]).transpose().sum(1)", "[4, 6]"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			for _, mode := range []object.ArrayStorageMode{object.BoxedArrays, object.PackedArrays, object.ChunkedArrays, object.AdaptiveArrays} {
				s := engine.NewSession(engine.Options{Typed: true, ExperimentalArrayStorage: mode})
				r := s.Execute("product.mk", tc.source)
				if len(r.Diagnostics) != 0 {
					t.Fatal(mode, r.Diagnostics)
				}
				if r.Value.Inspect() != tc.want {
					t.Fatalf("mode %v got %s want %s", mode, r.Value.Inspect(), tc.want)
				}
			}
		})
	}
}
