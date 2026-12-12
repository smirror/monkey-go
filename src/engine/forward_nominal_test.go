package engine

import "testing"

func TestForwardNominalAcrossStatements(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`let mut n=0; struct A{next:Option[B]}; n=n+1; alias Number=i64; let b=new B{x:42,a:none()}; struct B{x:Number,a:Option[A]}; n=n+1; (b.x,n)`,"(42, 2)")
	executeTypedWant(t,s,`new A{next:some(b)}.next.unwrapOr(b).x`,"42")
}
func TestForwardNominalGroupFailureDoesNotPublish(t *testing.T){
	s:=NewSession(Options{Typed:true})
	typedFailureWant(t,s,`struct A{b:B};let n=1;struct B{a:A}`,"cannot construct a finite value")
	executeTypedWant(t,s,`struct A{b:Option[B]};let n=42;struct B{a:A};new A{b:none()};n`,"42")
}
