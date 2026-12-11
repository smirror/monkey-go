package verify_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"strings"
	"testing"
)
func TestRecursiveGenericLayoutRejection(t *testing.T){
	checked:=engine.AnalyzeTypes("recursive.mk",`enum List[T]{Nil,Cons(T,List[T])}; fn f(xs:List[i64])->Bool{xs==xs}`)
	if len(checked.Diagnostics)!=0{t.Fatal(checked.Diagnostics)}
	_,err:=verify.Build(checked,verify.Options{Function:"f",Prove:true})
	if err==nil||!strings.Contains(err.Error(),"recursive nominal layouts"){t.Fatalf("want explicit unsupported recursive layout: %v",err)}
}
