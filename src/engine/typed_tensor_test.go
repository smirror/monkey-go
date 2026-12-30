package engine

import "testing"

func TestTypedDenseTensor(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let m=[1,2,3;4,5,6];m.transpose()", "[1, 4; 2, 5; 3, 6]")
	executeTypedWant(t, s, "let t:Tensor<i64>=m.transpose();t.shape()", "[3, 2]")
	executeTypedWant(t, s, "t.get([1,-1])", "Some(5)")
	executeTypedWant(t, s, "t.get([3,0])", "None")
	executeTypedWant(t, s, "match t.reshape([6]) { Ok(x)=>x.get([2]), Err(_)=>none() }", "Some(2)")
	executeTypedWant(t, s, "t.reshape([7]).isOk()", "false")
	executeTypedWant(t, s, "let scalar=[42;].reshape([]);scalar.isOk()", "true")
	executeTypedWant(t, s, "let a:Array<Array<i64>>=[[],[]];match a.toMatrix() { Ok(x)=>x.shape(), Err(_)=>[-1,-1] }", "[2, 0]")
	typedFailureWant(t, s, "t.get([true])", "cannot assign")
}
