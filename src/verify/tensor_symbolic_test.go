package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestSymbolicTensorOperations(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(x:Matrix<i64>){x.transpose().size()==x.size()}`, verify.Verified},
		{`fn f(x:Matrix<Bool>){x.transpose().size()==0}`, verify.Failed},
		{`fn f(x:Matrix<Bool>){x.transpose([1,-1]);true}`, verify.Failed},
		{`fn f(x:Tensor<i64>){x.rank()!=2 || x.transpose([-1,0]).size()==x.size()}`, verify.Verified},
		{`fn f(x:Tensor<i64>){x.transpose([0,1]);true}`, verify.Failed},
		{`fn f(x:Tensor<i64,0>){x.transpose([]).size()==1}`, verify.Verified},
		{`fn f(x:Array<i64>){x.broadcastTo([3,2]).isOk()==(x.len()==1 || x.len()==2)}`, verify.Verified},
		{`fn f(x:Matrix<i64>){!x.broadcastTo([2]).isOk()}`, verify.Verified},
		{`fn f(x:Matrix<i64>){x.shape()!=[2,0] || !x.broadcastTo([3,0]).isOk()}`, verify.Verified},
		{`fn f(x:Tensor<i64,0>){x.broadcastTo([2,3]).isOk()}`, verify.Verified},
		{`fn f(x:Tensor<i64>){x.broadcastTo([]).isOk()==(x.rank()==0)}`, verify.Verified},
		{`fn f(x:Tensor<i64>){x.broadcastTo([2,3]).isOk()}`, verify.Failed},
		{`fn f(x:Tensor<i64>){x.broadcastTo([-1]).errorValue()==some("invalid tensor dimension")}`, verify.Verified},
		{`fn f(x:Tensor<i64>){!x.broadcastTo([1048577]).isOk()}`, verify.Verified},
		{`fn f(x:Tensor<i64>){let z:Tensor<i64>=[0,0];x.mul(z).isOk()==(x.shape()==[2])}`, verify.Verified},
		{`fn f(x:Tensor<i64,3>){let z=Tensor.zeros<i64>([1,1,1]);x.mul(z).isOk()==(x.shape()==[1,1,1])}`, verify.Verified},
		{`fn f(x:Array<i64>){x.add([1]).isOk()==(x.len()==1)}`, verify.Failed},
		{`fn f(x:Array<i64>){x!=[3] || [5].sub(x).unwrapOr([])==[2]}`, verify.Verified},
		{`fn f(x:Matrix<i64>){x.shape()!=[1,1] || x.div([0;]).isOk()}`, verify.Failed},
		{`fn f(x:Array<i64>){x.len()==1 || x.div([0]).errorValue()==some("elementwise arithmetic requires equal shapes; use broadcastTo explicitly")}`, verify.Verified},
		{`fn f(x:Array<i64>){x.len()==1 || !x.div([1/0]).isOk()}`, verify.Failed},
		{`fn f(x:Array<i64>){x.len()==1 || x.add([0]).unwrapOr([4,5])==[4,5]}`, verify.Verified},
		{`fn f(x:Tensor<i64>){x.rank()==0 || x.sliceAxis(0,1,0).size()==0}`, verify.Verified},
		{`fn f(x:Tensor<i64,0>){x.sliceAxis(0,0,1);true}`, verify.Failed},
		{`fn f(x:Matrix<i64>){x!=[1,2;3,4] || x.sliceAxis(0,-1,9)==[3,4;]}`, verify.Verified},
		{`fn f(x:Matrix<i64>){x.shape()!=[0,4] || x.sliceAxis(0,-1,1).shape()==[0,4]}`, verify.Verified},
		{`fn f(x:Array<i64>,i:i64){x.sliceAxis(0,i,i).len()==0}`, verify.Verified},
		{`fn f(x:Array<i64>){x.sliceAxis(0,0,1/0);true}`, verify.Failed},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestSymbolicTensorRuntime(t *testing.T) {
	// Joining two values removes static shape knowledge. Compare the
	// same operation with both execution engines after the join.
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(){let z=Tensor.zeros<i64>([2,1,2]);let x=if true{[1,2,3,4].reshape([2,1,2]).unwrapOr(z)}else{z};let y=x.transpose([2,0,1]);y.shape()==[2,2,1] && y.flatten()==[1,3,2,4]}`, verify.Verified},
		{`fn f(){let x=if true{[1,2,3;4,5,6]}else{[0;]};x.transpose()==[1,4;2,5;3,6]}`, verify.Verified},
		{`fn f(){let x=if true{[1,2,3;4,5,6]}else{[0;]};x.transpose().get(0,1)==some(2)}`, verify.Failed},
		{`fn f(){let x:Tensor<i64>=if true{[1,2;3,4]}else{[0;]};x.transpose([-1,0]).flatten()==[1,3,2,4]}`, verify.Verified},
		{`fn f(){let x=if true{Tensor.zeros<i64>([2,0])}else{[0;]};x.transpose().shape()==[0,2]}`, verify.Verified},
		{`fn f(){let x=if true{Tensor.zeros<i64>([-1,0])}else{[0;]};x.transpose();true}`, verify.Failed},
		{`fn f(){let x=if true{[1;2]}else{[0;]};x.broadcastTo([2,3]).unwrapOr([0;])==[1,1,1;2,2,2]}`, verify.Verified},
		{`fn f(){let x:Tensor<i64>=if true{[1,2]}else{[0]};x.broadcastTo([2,2]).unwrapOr([0;])==[1,2;1,2]}`, verify.Verified},
		{`fn f(){let x=if true{[1,2]}else{[0]};x.broadcastTo([3]).unwrapOr([4,5])==[4,5]}`, verify.Verified},
		{`fn f(){let x=if true{[1/0,2]}else{[0]};!x.broadcastTo([3]).isOk()}`, verify.Failed},
		{`fn f(){let x=if true{[1,2;3,4]}else{[0;]};x.sliceAxis(0,-1,9).flatten()==[3,4]}`, verify.Verified},
		{`fn f(){let x=if false{[1]}else{[1,2]};!x.div([0]).isOk()}`, verify.Verified},
		{`fn f(){let x=if true{[1]}else{[1,2]};x.div([0]);true}`, verify.Failed},
		{`fn f(){let x=if true{[1,2]}else{[1]};[5,4].sub(x).unwrapOr([])==[4,2]}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkTensorRuntime(t, tc.source, tc.want)
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}
