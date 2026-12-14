package engine

import(
 "testing"
 "monkey-go/src/ast"
)

func TestTypeSessionForkAndReconcile(t *testing.T){
 s:=NewTypeSession()
 first:=s.Analyze("a.mk","let x=42")
 if len(first.Diagnostics)!=0{t.Fatal(first.Diagnostics)}
 staged:=s.Fork()
 result:=staged.Analyze("b.mk","let y=1")
 if len(result.Diagnostics)!=0{t.Fatal(result.Diagnostics)}
 if got:=s.Analyze("a.mk","y");len(got.Diagnostics)==0{t.Fatal("fork committed")}
 visible:=make(map[ast.Symbol]uint64)
 for id,binding:=range first.Analysis.Bindings{if binding.Symbol.Name=="x"{visible[binding.Symbol]=uint64(id)}}
 if err:=staged.ReconcileExecuted(visible);err!=nil{t.Fatal(err)}
 if got:=staged.Analyze("b.mk","y");len(got.Diagnostics)==0{t.Fatal("unexecuted binding retained")}
 if got:=staged.Analyze("b.mk","x");len(got.Diagnostics)!=0{t.Fatal(got.Diagnostics)}
 if err:=staged.ReconcileExecuted(map[ast.Symbol]uint64{{Name:"missing"}:999999});err==nil{t.Fatal("unknown root binding accepted")}
}
