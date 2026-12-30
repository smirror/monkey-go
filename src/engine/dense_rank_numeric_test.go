package engine

import "testing"

func TestTypedDenseRankNumeric(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `[1,2].add([3,4])`, "Ok([4, 6])")
	executeTypedWant(t, s, `[1,2;3,4].add([10,20;10,20])`, "Ok([11, 22; 13, 24])")
	executeTypedWant(t, s, `[1,2;3,4].add([10,20]).isOk()`, "false")
	executeTypedWant(t, s, `[1,2].sum(0).get([])`, "Some(3)")
	executeTypedWant(t, s, `[1,2;3,4].sum(1)`, "[3, 7]")
	executeTypedWant(t, s, `let m=[1,2;3,4]; let t:Tensor<i64>=m; m.add(t)`, "Ok(Tensor(shape=[2 2], values=[2, 4, 6, 8]))")
	executeTypedWant(t, s, `[1,2].matmul([1;2])`, "Ok([5])")
}
