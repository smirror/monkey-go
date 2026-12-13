package typecheck_test

import "testing"

func TestDenseViewTypes(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"[1,2;3,4].rank()","i64"},
		{"[1,2].rank()","i64"},
		{"[1,2].size()","i64"},
		{"[1,2;3,4].size()","i64"},
		{"[1;].toTensor().size()","i64"},
		{"[1,2;3,4].sliceAxis(1,0,1)","Matrix[i64]"},
		{"[1,2;3,4].toTensor().transpose([1,0])","Tensor[i64]"},
		{"[1,2;].toTensor().broadcastTo([3,2])","Result[Tensor[i64],String]"},
		{"[1,2;].toTensor().map(fn(x){string(x)})","Tensor[String]"},
		{"fn f[T](x:Tensor[T])->Tensor[T]{x.sliceAxis(0,0,1)};f([1;].toTensor())","Tensor[i64]"},
	}{
		t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})
	}
}
func TestDenseViewTypeRejections(t *testing.T){
	for _,tc:=range []struct{source,want string}{
		{"[1,2;].transpose([1,0])","wrong number of arguments"},
		{"[1,2;].toTensor().transpose()","wrong number of arguments"},
		{"[1,2;].toTensor().transpose([true])","cannot assign"},
		{"[1,2;].sliceAxis(true,0,1)","cannot assign"},
		{"[1,2;].broadcastTo([2,2])","requires Tensor"},
		{`"hello".rank()`,"requires Array, Matrix or Tensor"},
		{`"hello".size()`,"requires Array, Matrix or Tensor"},
		{"[1,2;].toTensor().broadcastTo([true])","cannot assign"},
	}{
		t.Run(tc.source,func(t *testing.T){reject(t,tc.source,tc.want)})
	}
}
