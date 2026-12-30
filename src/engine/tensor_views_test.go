package engine

import "testing"

func TestTensorAxisViews(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		source := "let m=[1,2,3;4,5,6]; let t=m.reshape(m.shape()).unwrapOr(m); (t.rank(),t.transpose([-1,0]).shape())"
		if typed {
			source = "let t:Tensor<i64>=[1,2,3;4,5,6]; (t.rank(),t.transpose([-1,0]).shape())"
		}
		executeTypedWant(t, s, source, "(2, [3, 2])")
		executeTypedWant(t, s, "t.sliceAxis(1,1,3)", "Tensor(shape=[2 2], values=[2, 3, 5, 6])")
		executeTypedWant(t, s, "let mut b=t.transpose([1,0]);b[1,1]=99;(t[1,1],b[1,1])", "(5, 99)")
		executeTypedWant(t, s, "[1,2,3;4,5,6].sliceAxis(-1,1,3)", "[2, 3; 5, 6]")
		executeTypedWant(t, s, "t.map(fn(x){x*2})", "Tensor(shape=[2 3], values=[2, 4, 6, 8, 10, 12])")
		typedFailureWant(t, s, "t.transpose([0,0])", "invalid tensor axis permutation")
		typedFailureWant(t, s, "t.sliceAxis(3,0,1)", "axis out of range")
	}
}
func TestTensorBroadcastValueSemantics(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let row:Tensor<i64>=[1,2,3;];let mut v=row.broadcastTo([2,3]).unwrapOr([0,0,0;0,0,0]);v[0,1]=99;(v[0,1],v[1,1],row[0,1])", "(99, 2, 2)")
	executeTypedWant(t, s, "let mut n=0;let b=row.broadcastTo([2,3]).unwrapOr([0,0,0;0,0,0]);b.map(fn(x){n+=x;x});n", "12")
	executeTypedWant(t, s, "row.broadcastTo([2,4]).isOk()", "false")
	executeTypedWant(t, s, "row.broadcastTo([0,3]).unwrapOr([0;]).shape()", "[0, 3]")
	executeTypedWant(t, s, "let scalar=Tensor.zeros<i64>([]);scalar.broadcastTo([2,2]).unwrapOr([0,0;0,0]).shape()", "[2, 2]")
	executeTypedWant(t, s, "row.broadcastTo([1048577,3]).isOk()", "false")
}
