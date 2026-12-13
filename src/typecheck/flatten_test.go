package typecheck_test

import "testing"

func TestFlattenTypes(t *testing.T){
	checkType(t,"[1,2;3,4].flatten()","Array[i64]")
	checkType(t,"[[1,2],[3]].flatten()","Array[Array[i64]]")
	checkType(t,"Tensor.zeros[i64]([2,3,4]).flatten()","Array[i64]")
	checkType(t,"Tensor.zeros[i64]([]).flatten()","Array[i64]")
	checkType(t,"fn f[T](x:Tensor[T]){x.flatten()}; f([1;].toTensor())","Array[i64]")
	checkType(t,"[1;2].toNestedArray()","Array[Array[i64]]")
	reject(t,"true.flatten()","flatten requires Array, Matrix or Tensor")
}
