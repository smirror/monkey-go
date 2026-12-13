package engine

import "testing"

func TestNestedReceiverImplAndModuleConformance(t *testing.T){
	files:=memoryModules{"lib.mk":`interface Read{read(self)->i64};struct N{x:i64};impl N:Read{read(self){self.x}};struct Box[T]{value:T};impl[T:Read] Box[Option[T]]:Read{read(self){42}};impl[T] Box[Array[T]]:Read{read(self){self.value.len()}};impl Box{of(value:T)->Box[T]{new Box[T]{value:value}}};{"Box":Box,"N":N,"Read":Read}`}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk");fn read[R:lib.Read](x:R){x.read()};(read(lib.Box.of(some(new lib.N{x:1}))),read(lib.Box.of([1,2])))`,"(42, 2)")
	typedFailureWant(t,s,`read(lib.Box.of(some(true)))`,"Bool does not satisfy interface Read")
}
