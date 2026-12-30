package engine

import "testing"

func TestDefinedCollectionSnapshots(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Scores Array<i64>;let s=Scores([1,2]);let mut copy=underlying(s);copy[0]=99;(underlying(s),copy)`, "([1, 2], [99, 2])")
	executeTypedWant(t, s, `method Scores.size(self){underlying(self).len()};(s.size(),s==Scores([1,2]))`, "(2, true)")
	executeTypedWant(t, s, `type Other Array<i64>;[s]==[Other([1,2])]`, "false")
	executeTypedWant(t, s, `const c=Scores([20,22]);underlying(c)`, "[20, 22]")
}
func TestDefinedCallableAndReferenceIdentity(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Job fn(lazy i64)->i64;let mut n=0;let f:fn(lazy i64)->i64=fn(lazy x:i64){n+=1;42};let job=Job(f);let g=underlying(job);(g(1/0),n,g==f)`, "(42, 1, true)")
	executeTypedWant(t, s, `type Counter fn()->i64;let mut n=1;let read:fn()->i64=fn(){n};let c=Counter(read);n=42;(underlying(c)(),underlying(c)==read)`, "(42, true)")
}
func TestDefinedTaggedAndNominalValues(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `type Maybe Option<i64>;let x=Maybe(none());let y=Maybe(some(42));(underlying(x),underlying(y),x==Maybe(none()))`, "(None, Some(42), true)")
	executeTypedWant(t, s, `type Outcome Result<i64,String>;underlying(Outcome(err("bad")))`, "Err(bad)")
	executeTypedWant(t, s, `type Value i64|String;let x=Value(42);underlying(x)`, "42")
	executeTypedWant(t, s, `struct P{x:i64};type Wrapped P;let a=Wrapped(P{x:42});P(a).x`, "42")
	executeTypedWant(t, s, `enum E{Empty,Full(i64)};type Boxed E;E(Boxed(E.Full(42)))`, "E.Full(42)")
}
