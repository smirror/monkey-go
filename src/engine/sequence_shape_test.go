package engine

import "testing"

func TestCommonSequenceShape(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		if typed {
			executeTypedWant(t,s,`let empty:Array[i64]=[]; empty.shape()`,"[0]")
		} else {
			executeTypedWant(t,s,`[].shape()`,"[0]")
		}
		executeTypedWant(t,s,`[[1],[2,3]].shape()`,"[2]")
		executeTypedWant(t, s, `let m=[1,2;3,4]; let mut dims=m.shape(); dims[0]=99; (dims,m.shape())`, "([99, 2], [2, 2])")
		executeTypedWant(t, s, `(m.sliceAxis(0,0,0).shape(),m.sliceAxis(1,0,0).shape())`, "([0, 2], [2, 0])")
		executeTypedWant(t, s, `let dims= [0].rest(); let scalar=[42;].toTensor().reshape(dims).unwrapOr([42;].toTensor()); scalar.shape()`, "[]")
		executeTypedWant(t, s, `let mut count=0; let make=fn(){count+=1;[42]}; (make().shape(),count)`, "([1], 1)")
	}
}
