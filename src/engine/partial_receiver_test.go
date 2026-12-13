package engine

import "testing"

func TestPartialReceiverAcrossModules(t *testing.T){
	files:=memoryModules{"lib.mk":`interface Reader{read(self)->i64};struct Pair[A,B]{first:A,second:B};method[T] Pair[String,T].get(self)->T{self.second};impl[T] Pair[i64,T]:Reader{read(self){self.first}};fn make[A,B](a:A,b:B)->Pair[A,B]{new Pair[A,B]{first:a,second:b}};{"Pair":Pair,"Reader":Reader,"make":make}`}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk");fn read[R:lib.Reader](x:R){x.read()};(lib.make("x",42).get(),read(lib.make(42,true)))`,"(42, 42)")
	typedFailureWant(t,s,`lib.make(1,42).get()`,"unknown field")
}
