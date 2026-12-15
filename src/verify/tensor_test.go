package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestTensorProofs(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x.get([-1,0])==some(3)}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x.get(0,-1).unwrapOr(0)==2}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x[7,1/0]==none()}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x[0,1/0]==none()}", verify.Failed},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x.get(7,1/0).isSome()}", verify.Failed},
		{"fn f(){let t=Tensor.zeros[i64]([2,3,4]);t.get(0,1,2)==some(0) && t.reshape([6,4]).isOk()}", verify.Verified},
		{"fn f(){let t=Tensor.zeros[f32]([]);t.get([]).isSome() && t.size()==1}", verify.Verified},
		{"fn f(){let t=Tensor.zeros[i64]([0,3]);let r=Tensor.zeros[i64]([3,0]);t==r}", verify.Failed},
		{"fn f(){Tensor.zeros[u8]([1048577]).size()>=0}", verify.Failed},
		{"fn f(){Tensor.zeros[i64]([-1]).size()>=0}", verify.Failed},
		{"fn f(){let t=Tensor.zeros[i64]([0,4,9223372036854775807]);t.size()==0}", verify.Verified},
		{"fn f(){[1,2;3,4].reshape([1,4,1]).isOk()}", verify.Verified},
		{"fn f(){[1,2;3,4].reshape([1,4,2]).isOk()}", verify.Failed},
		{"fn f(){[1,2].reshape([-1]).errorValue()==some(\"invalid tensor dimension\")}", verify.Verified},
		{"fn f(){let t:Tensor[i64]=[42];Tensor.narrow[Array[i64]](t).unwrapOr([])==[42]}", verify.Verified},
		{"fn f(){let t:Tensor[i64]=[42];Tensor.narrow[Matrix[i64]](t).isSome()}", verify.Failed},
		{"fn f(x:Tensor[Bool,4]){x.rank()==4}", verify.Verified},
		{"fn f(){let a:Tensor[i64,0]=Tensor.zeros[i64]([]);let b:Tensor[i64]=a;a==b}", verify.Verified},
		{"fn f(){let a:Result[Array[i64],String]=ok([1,2]);let b:Result[Tensor[i64],String]=a;b.isOk()}", verify.Verified},
		{"fn f(){let a=if true{[42]}else{[42;]};let b:Tensor[i64]=a;b.rank()==1}", verify.Verified},
		{"fn f(x:Tensor[i64]){x.rank()==1}", verify.Failed},
		{"fn f(x:Tensor[i64,3]){x.rank()==3}", verify.Verified},
		{"fn f(x:Tensor[i64,0]){x.size()==1}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[42]; x.rank()==1}", verify.Verified},
		{"fn f(x:Tensor[i64]){x.rank()==x.shape().len() && x.size()==x.flatten().len()}", verify.Verified},
		{"fn f(x:Tensor[i64,3]){let y:Tensor[i64]=x; y.shape()==x.shape()}", verify.Verified},
		{"fn f(){let x:Tensor[f64]=[0.0];let y:Tensor[f64]=[-0.0];x==y}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];x.flatten()==[1,2,3,4]}", verify.Verified},
		{"fn f(){let x:Tensor[i64]=[1,2;3,4];let y:Tensor[i64]=[1,2,3,4];x==y}", verify.Failed},
		{"fn f(){let x=some([1,2]);let y:Option[Tensor[i64]]=x;y.isSome()}", verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, tc.want)
		})
	}
}
func TestTensorSnapshotProof(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{"fn f(x:i64){let mut t=Tensor.zeros[i64]([1,2,3]);let old=t;t[0,-1,1]=x;t.get([0,1,1])==some(x)&&old.get(0,1,1)==some(0)}", verify.Verified},
		{"fn f(){let mut t:Tensor[i64]=[1,2]; t[1]+=3;t.get(1)==some(5)}", verify.Verified},
		{"fn f(){let mut t=Tensor.zeros[i64]([1,0,3]);t[0,0,0]=1;true}", verify.Failed},
		{"fn f(x:u8){let mut t:Tensor[u8]=[x]; t[0]+=1;true}", verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true, MaxLoopIterations: 3})
			checkQuery(t, q, tc.want)
		})
	}
}
