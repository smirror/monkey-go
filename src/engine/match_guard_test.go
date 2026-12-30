package engine

import "testing"

func TestCheckedMatchGuards(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut n=0; let v:Option<i64>=some(42); match v{Option.Some(x) if (n+=1)==0=>0,Option.Some(x) if x>0=>x,Option.Some(_)=>0,Option.None=>-1}", "42")
	executeTypedWant(t, s, "n", "1")
	executeTypedWant(t, s, "let f=fn(v:Option<i64>)->Option<i64>{match v{Some(x) if some(x)?>0=>some(x),_=>none()}}; f(some(42))", "Some(42)")
	typedFailureWant(t, s, "match v{Some(x) if x>0=>x,None=>0}", "non-exhaustive")
	typedFailureWant(t, s, "match v{Some(x) if x=>x,_=>0}", "cannot assign i64 to Bool")
}
