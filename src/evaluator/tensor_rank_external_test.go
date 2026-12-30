package evaluator_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestCheckedTensorNarrowRuntime(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Tensor.narrow<Tensor<i64,3>>(Tensor.zeros<i64>([1,1,1]))", "Some(Tensor(shape=[1 1 1], values=[0]))"},
		{"Tensor.narrow<Tensor<i64,1>>(Tensor.zeros<i64>([2]))", "Some([0, 0])"},
		{"Tensor.narrow<Tensor<i64,2>>(Tensor.zeros<i64>([1,2]))", "Some([0, 0;])"},
		{"Tensor.narrow<Tensor<i64,0>>(Tensor.zeros<i64>([]))", "Some(Tensor(shape=[], values=[0]))"},
		{"Tensor.narrow<Tensor<i64,2>>(Tensor.zeros<i64>([2]))", "None"},
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("narrow.mk", tc.source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		if r.Value.Inspect() != tc.want {
			t.Fatalf("got %s want %s", r.Value.Inspect(), tc.want)
		}
	}
}
