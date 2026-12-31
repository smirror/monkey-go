package evaluator

import "testing"

func TestDenseNumericUnchecked(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1,2,3;4,5,6].sum(0)", "Tensor(shape=[3], values=[5, 7, 9])"},
		{"[1,2,3;4,5,6].sum(-1)", "Tensor(shape=[2], values=[6, 15])"},
		{"[1,2,3;4,5,6].min(-1)", "Ok(Tensor(shape=[2], values=[1, 4]))"},
		{"[1,2,3;4,5,6].max(0)", "Ok(Tensor(shape=[3], values=[4, 5, 6]))"},
		{"[1,2;3,4].matmul([5,6;7,8])", "Ok([19, 22; 43, 50])"},
		{"[1,2;3,4].transpose().matmul([5;6])", "Ok([23; 34])"},
		{"[1,2;].broadcastTo([2,2]).unwrapOr([1,2;]).add([10;20].broadcastTo([2,2]).unwrapOr([10;20]))", "Ok(Tensor(shape=[2 2], values=[11, 12, 21, 22]))"},
		{"[1,2;].broadcastTo([2,2]).unwrapOr([1,2;]).sub([10;20].broadcastTo([2,2]).unwrapOr([10;20]))", "Ok(Tensor(shape=[2 2], values=[-9, -8, -19, -18]))"},
		{"[1,2;].broadcastTo([2,2]).unwrapOr([1,2;]).mul([10;20].broadcastTo([2,2]).unwrapOr([10;20]))", "Ok(Tensor(shape=[2 2], values=[10, 20, 20, 40]))"},
		{"[8,12;].broadcastTo([2,2]).unwrapOr([8,12;]).div([2;4].broadcastTo([2,2]).unwrapOr([2;4]))", "Ok(Tensor(shape=[2 2], values=[4, 6, 2, 3]))"},
		{"[1,2;].matmul([1,2;]).isOk()", "false"},
		{"[1,2;].add([10;20]).isOk()", "false"},
		{"[1,2;].add([1,2,3;]).isOk()", "false"},
		{"[1,2;].sliceAxis(1,0,0).min(1)", "Err(empty reduction axis)"},
		{"[1,2;].sliceAxis(0,0,0).min(1)", "Ok(Tensor(shape=[0], values=[]))"},
		{"[1,2;].sliceAxis(1,0,0).sum(1)", "Tensor(shape=[1], values=[0])"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
func TestDenseNumericRuntimeErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[1;].sum(2)", "invalid reduction axis or output size"},
		{"[1;].min(true)", "reduction axis must be i64"},
		{"[true;].sum(0)", "reduction requires primitive numeric elements"},
		{"[1,2.0;].sum(1)", "dense operands require the same primitive numeric type"},
		{"[1,2].matmul([1,true])", "dense operands require the same primitive numeric type"},
		{"[9223372036854775807].matmul([2])", "integer overflow: 9223372036854775807 * 2"},
		{"[9223372036854775807,1].matmul([1,1])", "integer overflow: 9223372036854775807 + 1"},
		{"[9223372036854775807,1].sum(0)", "integer overflow: 9223372036854775807 + 1"},
		{"[1;].matmul(1)", "dense operands require matching collection kinds"},
		{"[1;].div([0;])", "division by zero"},
		{"[1;].add([true;])", "dense operands require the same primitive numeric type"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestDenseI64PreservesFirstArithmeticFailure(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[9223372036854775807,1,-1;].sum(1)", "integer overflow: 9223372036854775807 + 1"},
		{"[9223372036854775807,1;].matmul([2;1])", "integer overflow: 9223372036854775807 * 2"},
		{"[9223372036854775807,1;].matmul([1;1])", "integer overflow: 9223372036854775807 + 1"},
		{"[1,2;].matmul([1;2.0])", "dense operands require the same primitive numeric type"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}
