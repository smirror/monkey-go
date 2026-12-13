package engine

import "testing"

func TestContextualTensorWidening(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`let a=[1,2]; let b:Tensor[i64]=a; b.shape()`,"[2]")
	executeTypedWant(t,s,`let m=[1,2;3,4]; let n:Tensor[i64]=m; n.get([1,0])`,"Some(3)")
	executeTypedWant(t,s,`let e:Tensor[i64]=[]; e.shape()`,"[0]")
	executeTypedWant(t,s,`fn second(x:Tensor[i64]){x.get([1])}; second([7,8])`,"Some(8)")
	executeTypedWant(t,s,`fn make()->Tensor[i64]{[9,10]}; make().shape()`,"[2]")
	executeTypedWant(t,s,`let mut a1=[1,2]; let mut t1:Tensor[i64]=a1; t1[0]=9; a1`,"[1, 2]")
}
