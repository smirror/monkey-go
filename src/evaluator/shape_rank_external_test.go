package evaluator_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestShapeRankRuntimeNormalization(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"Tensor.zeros<i64>([2])", "[0, 0]"},
		{"Tensor.zeros<f32>([1,2])", "[0.0, 0.0;]"},
		{"Tensor.zeros<i64>([])", "Tensor(shape=[], values=[0])"},
		{"let s=[2]; Tensor.zeros<i64>(s)", "Tensor(shape=[2], values=[0, 0])"},
		{"[1,2;3,4].reshape([4])", "Ok([1, 2, 3, 4])"},
		{"[1,2].broadcastTo([2,2])", "Ok([1, 2; 1, 2])"},
		{"let s=[2,2]; [1,2].broadcastTo(s)", "Ok(Tensor(shape=[2 2], values=[1, 2, 1, 2]))"},
		{"[1,2].reshape([3]).isOk()", "false"},
		{"[1,2].sum(0).get([])", "Some(3)"},
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("shape.mk", tc.source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		if got := r.Value.Inspect(); got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.source, got, tc.want)
		}
	}
}
