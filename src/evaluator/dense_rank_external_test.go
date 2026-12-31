package evaluator_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestCheckedDenseRankResults(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2].add([3,4])", "Ok([4, 6])"},
		{"[1,2;3,4].add([10,20;10,20])", "Ok([11, 22; 13, 24])"},
		{"[1,2;3,4].sum(0)", "[4, 6]"},
		{"[1,2].sum(0).get([])", "Some(3)"},
		{"[1,2;3,4].min(1)", "Ok([1, 3])"},
		{"[1,2;3,4].add([10,20]).isOk()", "false"},
		{"let d:Tensor<i64>=[1,2;3,4]; d.add([1,2;3,4])", "Ok(Tensor(shape=[2 2], values=[2, 4, 6, 8]))"},
		{"[1,2;3,4].matmul([1;2])", "Ok([5; 11])"},
		{"[1,2;3,4].matmul([1,2;]).isOk()", "false"},
		{"[1,2;].sliceAxis(1,0,0).min(1)", "Err(empty reduction axis)"},
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("numeric.mk", tc.source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		if got := r.Value.Inspect(); got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.source, got, tc.want)
		}
	}
}
