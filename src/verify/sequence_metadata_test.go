package verify_test

import(
	"context"
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

var sequenceMetadataCases=[]struct{source string;want verify.Status}{
	{"fn f(a:Tensor[i64,1]){a.rank()==1 && a.size()==a.len()}",verify.Verified},
	{"fn f(a:Tensor[i64,2]){a.rank()==2 && a.size()==a.flatten().len()}",verify.Verified},
	{"fn f(a:Matrix[i64]){a.size()>=0}",verify.Verified},
	{"fn f(){[1,2;3,4].flatten()==[1,2,3,4]}",verify.Verified},
	{"fn f(a:Array[i64]){a.flatten()==a}",verify.Verified},
	{"fn f(){[[1],[2,3]].flatten()==[[1],[2,3]]}",verify.Verified},
	{"fn f(){[1;2].rank()==1}",verify.Failed},
	{"fn f(){[1,2;3,4].flatten()==[1,3,2,4]}",verify.Failed},
}

func TestBuildSequenceMetadata(t *testing.T){
	for _,tc:=range sequenceMetadataCases{
		build(t,tc.source,verify.Options{Function:"f",Prove:true})
	}
}

func TestSequenceMetadataZ3(t *testing.T){
	if _,err:=exec.LookPath("z3");err!=nil{
		if os.Getenv("MONKEY_REQUIRE_Z3")=="1"{t.Fatal(err)}
		t.Skip("optional z3 executable not installed")
	}
	for _,tc:=range sequenceMetadataCases{
		t.Run(tc.source,func(t *testing.T){
			q:=build(t,tc.source,verify.Options{Function:"f",Prove:true})
			ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second)
			defer cancel()
			got,err:=verify.Solve(ctx,q)
			if err!=nil||got.Status!=tc.want{t.Fatalf("got %v %v want %s",got,err,tc.want)}
		})
	}
}

func TestTensorVerificationRejectsUnsupportedRank(t *testing.T){
	for _,source:=range []string{
		"fn f(x:Tensor[i64]){x.rank()==1}",
		"fn f(x:Tensor[i64,3]){x.rank()==3}",
		"fn f(x:Tensor[i64,0]){x.size()==1}",
		"fn f(){let x:Tensor[i64]=[42]; x.rank()==1}",
	}{
		checked:=engine.AnalyzeTypes("rank.mk",source)
		if len(checked.Diagnostics)!=0{t.Fatal(checked.Diagnostics)}
		_,err:=verify.Build(checked,verify.Options{Function:"f",Prove:true})
		if err==nil||!strings.Contains(err.Error(),"unsupported verification type Tensor"){
			t.Fatalf("unexpected verification result: %v",err)
		}
	}
}
