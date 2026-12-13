package engine

import "testing"

func TestTypedDenseNumericOperations(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let m=[1,2,3;4,5,6];m.sum(0)","[5, 7, 9]")
	executeTypedWant(t,s,"m.toTensor().min(1)","Ok(Tensor(shape=[2], values=[1, 4]))")
	executeTypedWant(t,s,"m.matmul([1;2;3])","Ok([14; 32])")
	executeTypedWant(t,s,"m.toTensor().add([10,20,30;10,20,30].toTensor())","Ok(Tensor(shape=[2 3], values=[11, 22, 33, 14, 25, 36]))")
	executeTypedWant(t,s,"let t=Tensor.zeros[i64]([2,4,3]); let a=Tensor.zeros[i64]([2,1,3]).broadcastTo([2,4,3]).unwrapOr(t); let b=Tensor.zeros[i64]([4,3]).broadcastTo([2,4,3]).unwrapOr(t); a.add(b).unwrapOr(t).shape()","[2, 4, 3]")
	executeTypedWant(t,s,"let a:Matrix[u8]=[1,2;3,4];let b:Matrix[u8]=[5,6;7,8];a.matmul(b)","Ok([19, 22; 43, 50])")
	typedFailureWant(t,s,"let a:Matrix[u8]=[255,1;];a.sum(1)","overflow")
	typedFailureWant(t,s,"let a:Matrix[u8]=[255;];a.matmul([2;])","overflow")
}
func TestTypedDenseEmptyNumericIdentity(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let t=Tensor.zeros[f32]([2,0]);t.sum(1)","Tensor(shape=[2], values=[0.0, 0.0])")
	executeTypedWant(t,s,"type(t.sum(1)[0])","F32")
	executeTypedWant(t,s,"t.min(1)","Err(empty reduction axis)")
	executeTypedWant(t,s,"t.max(0)","Ok(Tensor(shape=[0], values=[]))")
	executeTypedWant(t,s,"let b=Tensor.zeros[f32]([0,3]);t.matmul(b)","Ok(Tensor(shape=[2 3], values=[0.0, 0.0, 0.0, 0.0, 0.0, 0.0]))")
	executeTypedWant(t,s,"let a=Tensor.zeros[u128]([0]);type(a.sum(0).get([]).unwrapOr(u128(1)))","U128")
	executeTypedWant(t,s,"Tensor.zeros[i64]([0,3]).add(Tensor.zeros[i64]([0,3]))","Ok(Tensor(shape=[0 3], values=[]))")
}
func TestTypedDenseRankAndShapeErrors(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"Tensor.zeros[i64]([1,2,3]).matmul(Tensor.zeros[i64]([1,2,3])).isOk()","false")
	executeTypedWant(t,s,"Tensor.zeros[i64]([1024,1]).matmul(Tensor.zeros[i64]([1,2048])).isOk()","false")
	executeTypedWant(t,s,"Tensor.zeros[i64]([2,1,3]).add(Tensor.zeros[i64]([2,4])).isOk()","false")
	typedFailureWant(t,s,"Tensor.zeros[i64]([]).sum(0)","invalid reduction axis")
}
