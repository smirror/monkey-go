package engine

import "testing"

func TestDefinedCollectionSnapshots(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`alias Raw=Array<i64>;type Scores=Raw;let s=Scores([1,2]);let mut copy=Raw(s);copy[0]=99;(Raw(s),copy)`,"([1, 2], [99, 2])")
	executeTypedWant(t,s,`method Scores.size(self){Raw(self).len()};(s.size(),s==Scores([1,2]))`,"(2, true)")
	executeTypedWant(t,s,`type Other=Raw;[s]==[Other([1,2])]`,"false")
	executeTypedWant(t,s,`const c=Scores([20,22]);Raw(c)`,"[20, 22]")
}
func TestDefinedCallableAndReferenceIdentity(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`alias Raw=fn(lazy i64)->i64;type Job=Raw;let mut n=0;let f:Raw=fn(lazy x:i64){n+=1;42};let job=Job(f);let g=Raw(job);(g(1/0),n,g==f)`,"(42, 1, true)")
	executeTypedWant(t,s,`alias Getter=fn()->i64;type Counter=Getter;let mut n=1;let read:Getter=fn(){n};let c=Counter(read);n=42;(Getter(c)(),Getter(c)==read)`,"(42, true)")
}
func TestDefinedTaggedAndNominalValues(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`alias Raw=Option<i64>;type Maybe=Raw;let x=Maybe(none());let y=Maybe(some(42));(Raw(x),Raw(y),x==Maybe(none()))`,"(None, Some(42), true)")
	executeTypedWant(t,s,`alias R=Result<i64,String>;type Outcome=R;R(Outcome(err("bad")))`,"Err(bad)")
	executeTypedWant(t,s,`alias V=i64|String;type Value=V;let x=Value(42);V(x)`,"42")
	executeTypedWant(t,s,`struct P{x:i64};type Wrapped=P;let a=Wrapped(P{x:42});P(a).x`,"42")
	executeTypedWant(t,s,`enum E{Empty,Full(i64)};type Boxed=E;E(Boxed(E.Full(42)))`,"E.Full(42)")
}
