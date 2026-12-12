package engine

import "testing"

func TestAssociatedFunctionsAndConstants(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct P{x:i64}; fn P.make(x:i64)->P{new P{x:x}}; const P.DEFAULT:i64=6*7; P.make(P.DEFAULT).x","42")
	executeTypedWant(t,s,"let factory=P.make;factory(7).x","7")
	executeTypedWant(t,s,"alias Point=P; Point.DEFAULT","42")
	executeTypedWant(t,s,"fn P.sum(n:i64)->i64{if(n==0){0}else{n+P.sum(n-1)}};P.sum(9)","45")
	executeTypedWant(t,s,"method P.make(self)->i64{self.x}; (P.make(3).x, new P{x:4}.make())","(3, 4)")
	typedFailureWant(t,s,"const Point.DEFAULT=0","duplicate associated member")
	typedFailureWant(t,s,"P.DEFAULT=3","cannot assign to type member")
	typedFailureWant(t,s,"enum E{A}; fn E.A()->i64{0}","conflicts with variant")
	executeTypedWant(t,s,"P.DEFAULT","42")
}

func TestAssociatedMemberExecutionBoundary(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"struct P{x:i64}; ()","()")
	typedFailureWant(t,s,"1/0; fn P.unexecuted()->i64{42}","division by zero")
	executeTypedWant(t,s,"fn P.unexecuted()->i64{43};P.unexecuted()","43")
	typedFailureWant(t,NewSession(Options{}),"fn P.f()->i64{42}","associated declarations require static checking")
}
