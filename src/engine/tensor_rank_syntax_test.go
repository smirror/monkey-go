package engine

import "testing"

func TestCheckedTensorNarrowing(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let t=Tensor.zeros<i64>([1,2,3]); Tensor.narrow<Tensor<i64,2>>(t)`, "None")
	executeTypedWant(t, s, `let v=Tensor.narrow<Tensor<i64,3>>(t); match v{Some(x)=>x.shape(),None=>[-1]}`, "[1, 2, 3]")
	executeTypedWant(t, s, `let m:Tensor<i64>=[1,2;3,4]; Tensor.narrow<Tensor<i64,2>>(m)`, "Some([1, 2; 3, 4])")
	executeTypedWant(t, s, `let dims=[4]; Tensor.narrow<Tensor<i64,1>>(m.reshape(dims).unwrapOr(m))`, "Some([1, 2, 3, 4])")
	executeTypedWant(t, s, `Tensor.narrow<Tensor<i64,0>>(Tensor.zeros<i64>([]))`, "Some(Tensor(shape=[], values=[0]))")
}

func TestGenericFixedTensorRank(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `fn shape<T>(v:Tensor<T,3>){v.shape()}; let v=Tensor.narrow<Tensor<i64,3>>(Tensor.zeros<i64>([1,2,3])); match v{Some(x)=>shape(x),None=>[-1]}`, "[1, 2, 3]")
	executeTypedWant(t, s, `fn narrow<T>(x:Tensor<T>)->Option<Tensor<T,3>>{Tensor.narrow<Tensor<T,3>>(x)}; narrow(Tensor.zeros<i64>([0,2,3]))`, "Some(Tensor(shape=[0 2 3], values=[]))")
}
