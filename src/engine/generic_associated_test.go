package engine

import "testing"

func TestGenericAssociatedFunctions(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`struct P{x:i64};fn P.id[T](x:T)->T{x};(P.id(42),P.id[String]("ok"))`,"(42, ok)")
	executeTypedWant(t,s,`let f=P.id; (f(true),f(42))`,"(true, 42)")
	executeTypedWant(t,s,`fn P.repeat[T](x:T,n:i64)->T{if(n==0){x}else{P.repeat[T](x,n-1)}};P.repeat(42,4)`,"42")
	typedFailureWant(t,s,`fn P.bad[T](x:T)->T{P.bad[i64](42)}`,"recursive calls must preserve")
}

func TestAssociatedModuleExports(t *testing.T){
	files:=memoryModules{
		"lib.mk":`struct P{x:i64};let offset=40;fn P.make[T](x:T)->T{x};fn P.answer()->i64{offset+2};const P.DEFAULT=42;{"P":P}`,
		"other.mk":`struct P{x:i64};const P.DEFAULT=9;{"P":P}`,
		"re.mk":`let lib=import("lib.mk");alias P=lib.P;{"P":P}`,
	}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk");let other=import("other.mk");(lib.P.answer(),lib.P.DEFAULT,other.P.DEFAULT,lib.P.make[String]("x"))`,"(42, 42, 9, x)")
	executeTypedWant(t,s,`alias Local=lib.P;let f=Local.make;(Local.DEFAULT,f(42))`,"(42, 42)")
	executeTypedWant(t,s,`let re=import("re.mk");(re.P.answer(),re.P.make(true))`,"(42, true)")
}
