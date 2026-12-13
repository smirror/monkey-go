package evaluator

import "testing"

func TestDenseNumericUnchecked(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"[1,2,3;4,5,6].sum(0)","Tensor(shape=[3], values=[5, 7, 9])"},
		{"[1,2,3;4,5,6].toTensor().sum(-1)","Tensor(shape=[2], values=[6, 15])"},
		{"[1,2,3;4,5,6].min(-1)","Ok(Tensor(shape=[2], values=[1, 4]))"},
		{"[1,2,3;4,5,6].max(0)","Ok(Tensor(shape=[3], values=[4, 5, 6]))"},
		{"[1,2;3,4].matmul([5,6;7,8])","Ok([19, 22; 43, 50])"},
		{"[1,2;3,4].transpose().matmul([5;6])","Ok([23; 34])"},
		{"[1,2;].toTensor().broadcastTo([2,2]).unwrapOr([1,2;].toTensor()).add([10;20].toTensor().broadcastTo([2,2]).unwrapOr([10;20].toTensor()))","Ok(Tensor(shape=[2 2], values=[11, 12, 21, 22]))"},
		{"[1,2;].toTensor().broadcastTo([2,2]).unwrapOr([1,2;].toTensor()).sub([10;20].toTensor().broadcastTo([2,2]).unwrapOr([10;20].toTensor()))","Ok(Tensor(shape=[2 2], values=[-9, -8, -19, -18]))"},
		{"[1,2;].toTensor().broadcastTo([2,2]).unwrapOr([1,2;].toTensor()).mul([10;20].toTensor().broadcastTo([2,2]).unwrapOr([10;20].toTensor()))","Ok(Tensor(shape=[2 2], values=[10, 20, 20, 40]))"},
		{"[8,12;].toTensor().broadcastTo([2,2]).unwrapOr([8,12;].toTensor()).div([2;4].toTensor().broadcastTo([2,2]).unwrapOr([2;4].toTensor()))","Ok(Tensor(shape=[2 2], values=[4, 6, 2, 3]))"},
		{"[1,2;].matmul([1,2;]).isOk()","false"},
		{"[1,2;].toTensor().add([10;20].toTensor()).isOk()","false"},
		{"[1,2;].toTensor().add([1,2,3;].toTensor()).isOk()","false"},
		{"[1,2;].toTensor().sliceAxis(1,0,0).min(1)","Err(empty reduction axis)"},
		{"[1,2;].toTensor().sliceAxis(0,0,0).min(1)","Ok(Tensor(shape=[0], values=[]))"},
		{"[1,2;].toTensor().sliceAxis(1,0,0).sum(1)","Tensor(shape=[1], values=[0])"},
	}{
		t.Run(tc.source,func(t *testing.T){if got:=evalOperatorInput(t,tc.source).Inspect();got!=tc.want{t.Fatalf("got %s want %s",got,tc.want)}})
	}
}
func TestDenseNumericRuntimeErrors(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"[1;].sum(2)","invalid reduction axis or output size"},
		{"[1;].min(true)","reduction axis must be i64"},
		{"[true;].sum(0)","reduction requires primitive numeric elements"},
		{"[1,2.0;].sum(1)","dense operands require the same primitive numeric type"},
		{"[1;].matmul(1)","dense operands require matching collection kinds"},
		{"[1;].toTensor().div([0;].toTensor())","division by zero"},
		{"[1;].add([true;])","dense operands require the same primitive numeric type"},
	}{
		t.Run(tc.source,func(t *testing.T){checkOperatorError(t,tc.source,tc.want)})
	}
}
