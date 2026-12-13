package engine

import "testing"

func TestForwardAliasWithImportedType(t *testing.T){
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:memoryModules{
		"lib.mk":`struct Point{x:i64};{"Point":Point}`,
		"graph.mk":`alias Children=Array[Node];struct Node{children:Children};fn make()->Node{new Node{children:[]}};{"Node":Node,"make":make}`,
	}}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); struct A{next:Tail}; alias Tail=Option[lib.Point]; new A{next:some(new lib.Point{x:42})}.next.unwrapOr(new lib.Point{x:0}).x`,"42")
	executeTypedWant(t,s,`let graph=import("graph.mk"); graph.make()==graph.make()`,"true")
	typedFailureWant(t,s,`struct Bad{next:X};alias X=Array[X]`,"cyclic transparent alias dependency")
	executeTypedWant(t,s,`struct Bad{next:X};alias X=Option[Bad];new Bad{next:none()}.next`,"None")
}
