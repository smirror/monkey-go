package engine

import "testing"

func TestGenericAliasesAcrossSubmissions(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`alias P<A,B>=Tuple<A,B>; alias Same<T>=P<T,T>; ()`,"()")
	executeTypedWant(t,s,`fn dup<T>(x:T)->Same<T>{(x,x)}; dup(21)`,"(21, 21)")
	executeTypedWant(t,s,`alias F<T>=fn(lazy T)->T; let mut f:F<i64>=fn(lazy x:i64)->i64{42}; f(1/0)`,"42")
	executeTypedWant(t,s,`alias Identity<T>=T; alias Pair<T>=Tuple<Identity<T>,Bool>; let (g,_):Pair<F<i64>>=(fn(lazy x:i64)->i64{42},true); g(1/0)`,"42")
	executeTypedWant(t,s,`struct Box<T>{value:T}; alias W<T>=Box<T>; let b=W<i64>{value:42}; let Box<i64>{value}=b; value`,"42")
	typedFailureWant(t,s,`alias Bad<T>=Missing<T>`,"unknown or unsupported type")
	executeTypedWant(t,s,`alias Bad<T>=Array<T>; let a:Bad<i64>=[42]; a`,"[42]")
}

func TestClosedGenericAliasApplicationExport(t *testing.T) {
	files:=memoryModules{"lib.mk":`alias P<T>=Tuple<T,T>; alias Pair=P<i64>; {"Pair":Pair}`}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); let p:lib.Pair=(20,22); p[0]+p[1]`,"42")
}
