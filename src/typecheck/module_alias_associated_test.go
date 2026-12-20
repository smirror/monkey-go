package typecheck_test

import(
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"testing"
	"strings"
)

type associatedModuleSources map[string]string
func(s associatedModuleSources) ReadText(name string)(string,fileio.Failure){
	if text,ok:=s[name];ok{return text,""}
	return "",fileio.Failure("not found")
}

func associatedModuleSession()*engine.TypeSession{
	return engine.NewTypeSessionWithModules(engine.ModuleOptions{Source:associatedModuleSources{
		"lib.mk":`struct Pair<A,B>{a:A,b:B};impl Pair{of(a:A,b:B)->Pair<A,B>{Pair<A,B>{a:a,b:b}} const N=42;};alias Flip<A,B>=Pair<B,A>;struct P{x:i64};impl P{const N=40;};{"Flip":Flip,"P":P}`,
		"other.mk":`let lib=import("lib.mk");alias Fixed<T>=lib.Flip<i64,T>;alias Q=lib.P;{"Fixed":Fixed,"Q":Q}`,
	}})
}

func checkAssociatedType(t *testing.T,s *engine.TypeSession,source,want string){
	t.Helper()
	result:=s.Analyze("member.mk",source)
	if len(result.Diagnostics)!=0{t.Fatal(source,result.Diagnostics)}
	if typecheck.Display(result.Type)!=want{t.Fatal(source,typecheck.Display(result.Type),want)}
}

func rejectAssociatedType(t *testing.T,s *engine.TypeSession,source,want string){
	t.Helper()
	result:=s.Analyze("member.mk",source)
	for _,d:=range result.Diagnostics{if strings.Contains(d.Message,want){return}}
	t.Fatal(source,result.Diagnostics)
}

func TestModuleAliasAssociatedTyping(t *testing.T){
	s:=associatedModuleSession()
	checkAssociatedType(t,s,`let lib=import("lib.mk");lib.Flip<Bool,i64>.of(42,true).a`,"i64")
	checkAssociatedType(t,s,`lib.P.N`,"i64")
	checkAssociatedType(t,s,`alias Local<T>=lib.Flip<i64,T>;Local<Bool>.of(true,42).b`,"i64")
	checkAssociatedType(t,s,`let other=import("other.mk");other.Fixed<Bool>.N`,"i64")
	checkAssociatedType(t,s,`other.Q.N`,"i64")
	rejectAssociatedType(t,s,`lib.Flip<Bool>.of(42,true)`,"invalid type arguments")
	rejectAssociatedType(t,s,`lib.Flip<Bool,i64>.missing`,"")
}
