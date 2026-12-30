package engine

import "testing"

func TestShapeRankResults(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `Tensor.zeros<i64>([2])`, "[0, 0]")
	executeTypedWant(t, s, `Tensor.zeros<i64>([2,2])`, "[0, 0; 0, 0]")
	executeTypedWant(t, s, `[1,2;3,4].reshape([4])`, "Ok([1, 2, 3, 4])")
	executeTypedWant(t, s, `[1,2].broadcastTo([2,2])`, "Ok([1, 2; 1, 2])")
	executeTypedWant(t, s, `let s=[2,2]; [1,2].broadcastTo(s)`, "Ok(Tensor(shape=[2 2], values=[1, 2, 1, 2]))")
	executeTypedWant(t, s, `[1,2,3].sliceAxis(-1,1,3)`, "[2, 3]")
}
