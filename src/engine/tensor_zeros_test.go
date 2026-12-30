package engine

import "testing"

func TestTensorZerosAndIndexUpdates(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut t=Tensor.zeros<i64>([2,3,4]);t.shape()", "[2, 3, 4]")
	executeTypedWant(t, s, "let before=t;t[0,1,2]=42;(before[0,1,2],t[0,1,2])", "(0, 42)")
	executeTypedWant(t, s, "t[0,-2,-2]+=1;t[0,1,2]", "43")
	executeTypedWant(t, s, "(t[0,1],t[0,1,8],t[8,1,2])", "(None, None, None)")
	executeTypedWant(t, s, "t[8,1/0,0]", "None")
	executeTypedWant(t, s, "let mut a=[t];a[0,0,1,2]=99;(a[0,0,1,2],t[0,1,2])", "(99, 43)")
	typedFailureWant(t, s, "t[0,1]=1/0", "tensor update index")
	typedFailureWant(t, s, "t[0,1,2]=true", "cannot assign")
}
func TestTensorZerosShapesAndWidths(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "Tensor.zeros<i64>([]).get([])", "Some(0)")
	executeTypedWant(t, s, "Tensor.zeros<u128>([1])[0]", "0")
	executeTypedWant(t, s, "Tensor.zeros<f32>([1])[0]", "0.0")
	executeTypedWant(t, s, "Tensor.zeros<i64>([0,3]).shape()", "[0, 3]")
	typedFailureWant(t, s, "Tensor.zeros<String>([1])", "primitive numeric")
	typedFailureWant(t, s, "Tensor.zeros<i64>([-1])", "invalid tensor shape")
	typedFailureWant(t, s, "Tensor.zeros<i64>([1048577])", "allocation limit")
	typedFailureWant(t, s, "Tensor.zeros<i64>([9223372036854775807,2])", "overflow")
}
