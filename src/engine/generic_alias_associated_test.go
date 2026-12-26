package engine

import "testing"

func TestGenericAliasAssociatedMembers(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`struct Pair<A,B>{a:A,b:B}; impl Pair { of(a:A,b:B)->Pair<A,B>{Pair<A,B>{a:a,b:b}} const DEFAULT:i64=42; }; alias Flip<A,B>=Pair<B,A>; alias Fixed<T>=Pair<T,i64>; ()`,"()")
	executeTypedWant(t,s,`let p=Flip<Bool,i64>.of(42,true); (p.a,p.b)`,"(42, true)")
	executeTypedWant(t,s,`let f=Fixed<Bool>.of; f(true,42).b`,"42")
	executeTypedWant(t,s,`const x=Fixed<Bool>.DEFAULT+1; x`,"43")
	typedFailureWant(t,s,`Flip.of(42,true)`,"invalid type arguments")
	typedFailureWant(t,s,`Flip<i64>.of(42,true)`,"invalid type arguments")
	typedFailureWant(t,s,`Flip<Bool,i64>.of(true,42)`,"")
}

func TestPublicGenericAliasAssociatedMembers(t *testing.T){
	files:=memoryModules{
		"lib.mk":`struct Pair<A,B>{a:A,b:B}; impl Pair { of(a:A,b:B)->Pair<A,B>{Pair<A,B>{a:a,b:b}} const DEFAULT:i64=42; }; alias Flip<A,B>=Pair<B,A>; {"Flip":Flip}`,
		"other.mk":`let lib=import("lib.mk"); alias Fixed<T>=lib.Flip<i64,T>; {"Fixed":Fixed}`,
	}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); let p=lib.Flip<Bool,i64>.of(42,true); (p.a,p.b)`,"(42, true)")
	executeTypedWant(t,s,`let factory=lib.Flip<i64,Bool>.of; factory(true,42).b`,"42")
	executeTypedWant(t,s,`lib.Flip<Bool,i64>.DEFAULT`,"42")
	executeTypedWant(t,s,`let other=import("other.mk"); other.Fixed<Bool>.of(true,42).b`,"42")
	executeTypedWant(t,s,`other.Fixed<Bool>.DEFAULT`,"42")
	typedFailureWant(t,s,`let bad:lib.Pair<i64,Bool>=lib.Flip<Bool,i64>.of(42,true)`,"has no exported type")
	typedFailureWant(t,s,`lib.Flip.of(42,true)`,"invalid type arguments")
	typedFailureWant(t,s,`lib.Flip<Bool>.of(42,true)`,"invalid type arguments")
}
