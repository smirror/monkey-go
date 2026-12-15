package vm

import(
 "testing"
 "monkey-go/src/compiler"
 "monkey-go/src/engine"
)

func TestPersistentMachineReusesClosures(t *testing.T){
 analysis:=engine.NewTypeSession()
 var compile compiler.Session
 runtime:=NewSession(Options{})
 for _,tc:=range []struct{source,want string}{
  {"let mut x=40","40"},
  {"fn read()->i64{x}","<compiled function>"},
  {"x+=2","42"},
  {"read()","42"},
 }{
  p,reports:=compile.Compile(analysis.Analyze("repl.mk",tc.source))
  if len(reports)!=0{t.Fatal(reports)}
  result,accepted:=runtime.Append(p)
  if !accepted||len(result.Diagnostics)!=0{t.Fatal(result)}
  if result.Value.Inspect()!=tc.want{t.Fatal(result.Value)}
 }
}

func TestPersistentMachineRestoresRootAfterError(t *testing.T){
 analysis:=engine.NewTypeSession()
 var compile compiler.Session
 runtime:=NewSession(Options{})
 for _,tc:=range []struct{source,want string;failed bool}{
  {"let mut x=1;fn fail()->i64{x=2;1/0};x","1",false},
  {"fail()","",true},
  {"x","2",false},
 }{
  p,reports:=compile.Compile(analysis.Analyze("repl.mk",tc.source))
  if len(reports)!=0{t.Fatal(reports)}
  result,accepted:=runtime.Append(p)
  if !accepted{t.Fatal(result)}
  assertPersistentResult(t,result,tc.want,tc.failed)
 }
}

func assertPersistentResult(t *testing.T,result Result,want string,failed bool){
 t.Helper()
 if failed{
  if len(result.Diagnostics)!=1{t.Fatal(result)}
  return
 }
 if len(result.Diagnostics)!=0{t.Fatal(result)}
 if result.Value.Inspect()!=want{t.Fatal(result.Value)}
}
