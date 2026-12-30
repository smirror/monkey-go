package verify_test

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strings"
	"testing"
)

func TestTensorKernelProofs(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{"fn f(){[1,2].add([1,2]).unwrapOr([1/0]).size()==2}", verify.Failed},
		{"fn f(){[1,2;3,4].transpose().flatten().matmul([1,2,3,4]).unwrapOr(Tensor.zeros<i64>([])).get([])==some(29)}", verify.Verified},
		{"fn f(){let z=Tensor.zeros<i64>([0,9223372036854775807]);z.matmul(Tensor.zeros<i64>([9223372036854775807,0])).unwrapOr([1;]).shape()==[0,0]}", verify.Verified},
		{"fn f(){[1,2;3,4].map(fn(x){x*2}).sliceAxis(1,0,1).toArray()==[[2],[6]]}", verify.Verified},
		{"fn f(){let rows:[[i64]]=[[],[]];Tensor.zeros<i64>([2,0]).toArray()==rows}", verify.Verified},
		{"fn f(x:i64){[x,2;3,4].map(fn(v){v>0}).get(0,0)==some(x>0)}", verify.Verified},
		{"fn f(x:u8){let a:Array<u8>=[x];a.map(fn(v){v+1}).size()==1}", verify.Failed},
		{"fn f(){let b=Tensor.zeros<i64>([2,2,1]);let r=[2,3;].broadcastTo([2,1,2]).unwrapOr(b).matmul(b.map(fn(x){x+2})); r.unwrapOr(b).flatten()==[10,10]}", verify.Verified},
		{"fn f(x:i64){[x,2;3,4].transpose().flatten()==[x,3,2,4]}", verify.Verified},
		{"fn f(){[1,2;3,4].transpose([0,0]).size()==4}", verify.Failed},
		{"fn f(){let x:Tensor<i64>=[1,2;3,4];x.transpose([-1,0]).sliceAxis(0,-1,9).flatten()==[2,4]}", verify.Verified},
		{"fn f(){[1,2,3].sliceAxis(-1,-2,5)==[2,3]}", verify.Verified},
		{"fn f(){[1,2,3].sliceAxis(-2,0,1).size()==1}", verify.Failed},
		{"fn f(){[1,2].broadcastTo([2,2]).unwrapOr([0;]).sum(0)==[2,4]}", verify.Verified},
		{"fn f(){[1,2].broadcastTo([3]).isOk()}", verify.Failed},
		{"fn f(){[1].broadcastTo([-1]).errorValue()==some(\"invalid tensor dimension\")}", verify.Verified},
		{"fn f(){[1].broadcastTo([1048577]).isOk()}", verify.Failed},
		{"fn f(){[1,2;3,4].sum(-1)==[3,7]}", verify.Verified},
		{"fn f(){[1,2;3,4].sum(2).size()>0}", verify.Failed},
		{"fn f(){Tensor.zeros<i64>([2,0]).sum(1)==[0,0]}", verify.Verified},
		{"fn f(){Tensor.zeros<i64>([2,0]).min(1).errorValue()==some(\"empty reduction axis\")}", verify.Verified},
		{"fn f(){Tensor.zeros<i64>([0,0]).max(0).isOk()}", verify.Verified},
		{"fn f(){[1,2;3,4].max(0).unwrapOr([])==[3,4]}", verify.Verified},
		{"fn f(){[3.0,1.0;2.0,4.0].min(0).unwrapOr([])==[2.0,1.0]}", verify.Verified},
		{"fn f(x:i64){[x,1;2,3].sum(0).size()==2}", verify.Failed},
		{"fn f(x:i64){[x,0;0,0].sum(0)==[x,0]}", verify.Verified},
		{"fn f(){[1,2].add([3,4]).unwrapOr([])==[4,6]}", verify.Verified},
		{"fn f(){[1,2].sub([3,4]).unwrapOr([])==[-2,-2]}", verify.Verified},
		{"fn f(){[1.0,2.0].mul([2.0,1.5]).unwrapOr([])==[2.0,3.0]}", verify.Verified},
		{"fn f(){[1,2].div([2,0]).isOk()}", verify.Failed},
		{"fn f(){[1.0].div([-0.0]).isOk()}", verify.Failed},
		{"fn f(){[1,2].add([1]).isOk()}", verify.Failed},
		{"fn f(){[1,2].matmul([3,4]).unwrapOr(Tensor.zeros<i64>([])).get([])==some(11)}", verify.Verified},
		{"fn f(){[1,2;3,4].matmul([5,6]).unwrapOr([])==[17,39]}", verify.Verified},
		{"fn f(){[5,6].matmul([1,2;3,4]).unwrapOr([])==[23,34]}", verify.Verified},
		{"fn f(x:i64){[x,2;3,4].matmul([1,0;0,1]).unwrapOr([0;])==[x,2;3,4]}", verify.Verified},
		{"fn f(){[1,2].matmul([1]).isOk()}", verify.Failed},
		{"fn f(){[9223372036854775807,1,-1].matmul([1,1,1]).isOk()}", verify.Failed},
		{"fn f(){let a:Array<u8>=[255];let b:Array<u8>=[2];a.matmul(b).isOk()}", verify.Failed},
		{"fn f(){let t=Tensor.zeros<i64>([2,0]);t.matmul(Tensor.zeros<i64>([0,3])).unwrapOr([0;]).flatten()==[0,0,0,0,0,0]}", verify.Verified},
		{"fn f(){Tensor.zeros<i64>([2000,0]).matmul(Tensor.zeros<i64>([0,2000])).isOk()}", verify.Failed},
		{"fn f(){let z=Tensor.zeros<i64>([1,1,1]);let a=[1,2;3,4].reshape([2,1,2]).unwrapOr(z);let b=[5,6;7,8].reshape([2,2,1]).unwrapOr(z);a.matmul(b).unwrapOr(z).flatten()==[17,53]}", verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if strings.HasPrefix(tc.source, "fn f()") {
				checkTensorRuntime(t, tc.source, tc.want)
			}
			q := build(t, tc.source, verify.Options{Function: "f", Prove: true})
			checkQuery(t, q, tc.want)
		})
	}
}

func TestTensorExpansionGuards(t *testing.T) {
	for _, tc := range []struct{ source, reason string }{
		{"fn f(){Tensor.zeros<i64>([5000,0]).toArray().len()==5000}", "expansion limit"},
		{"fn f(){[1].broadcastTo([2,3]).unwrapOr([0;]).matmul(Tensor.zeros<i64>([3,2000])).isOk()}", "expansion limit"},
		{"fn f(n:i64){[1,2;].map(fn(x){x+n}).size()==2}", "nonlocal"},
		{"fn id(i:i64){i};fn f(){[1;].map(id).size()==1}", "function literal"},
		{"fn f(x:Tensor<i64>,y:Tensor<i64>){x.add(y).isOk()}", "known shape"},
		{"fn f(x:Tensor<i64>){x.sliceAxis(1,0,1).size()==1}", "known shape"},
		{"fn f(x:Array<i64>){x.add([1]).unwrapOr([1,2]).sum(0).size()==1}", "known shape"},
		{"fn f(x:Matrix<i64>,a:Array<i64>){x.transpose(a).size()==0}", "literal axes"},
		{"fn f(x:Tensor<i64>,a:Array<i64>){x.broadcastTo(a).isOk()}", "literal shape"},
		{"fn f(x:Tensor<i64>){x.broadcastTo([4096]).isOk()}", "expansion limit"},
		{"fn f(x:Matrix<i64>){x.broadcastTo([1,2]).unwrapOr([1;]).sum(0).size()==2}", "known shape"},
		{"fn f(x:i64){[1,2;3,4].sum(x).size()==2}", "literal axis"},
		{"fn f(a:Array<i64>){[1,2;3,4].transpose(a).size()==4}", "literal axes"},
		{"fn f(x:i64){[1].sliceAxis(x,0,1).size()==1}", "literal axis"},
		{"fn f(a:Array<i64>){[1].broadcastTo(a).isOk()}", "literal shape"},
		{"fn f(){[1].reshape([2]).unwrapOr([1]).sum(0).size()==1}", "known shape"},
		{"fn f(){[1].broadcastTo([1048576]).isOk()}", "expansion limit"},
		{"fn f(){Tensor.zeros<i64>([0,5000]).sum(0).size()==5000}", "expansion limit"},
		{"fn f(){let m=Tensor.zeros<i64>([50,50]);m.matmul(m).isOk()}", "expansion limit"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checked := engine.AnalyzeTypes("guard.mk", tc.source)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			_, err := verify.Build(checked, verify.Options{Function: "f", Prove: true})
			if err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("want %s, got %v", tc.reason, err)
			}
		})
	}
}

func checkTensorRuntime(t *testing.T, source string, want verify.Status) {
	t.Helper()
	program := source + "; f()"
	reference := engine.NewSession(engine.Options{Typed: true}).Execute("proof.mk", program)
	compiled := vmrepl.NewSession(vm.Options{}).Execute("proof.mk", program)
	for _, r := range []engine.Result{reference, compiled} {
		if len(r.Diagnostics) > 0 {
			if want != verify.Failed || r.Diagnostics[0].Kind != diagnostic.Runtime {
				t.Fatal(r.Diagnostics)
			}
			continue
		}
		if r.Value == nil || (r.Value.Inspect() == "true") != (want == verify.Verified) {
			t.Fatalf("runtime result %v, proof %s", r.Value, want)
		}
	}
}
