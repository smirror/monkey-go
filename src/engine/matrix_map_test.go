package engine

import "testing"

func TestMatrixMapPreservesShapeAndValues(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `let mut m=[1,2;3,4]; let mapped=m.map(fn(x){x*2}); mapped`, "[2, 4; 6, 8]")
		executeTypedWant(t, s, `m[0,0]=9; (mapped.shape(),mapped[-1,-1])`, "([2, 2], 8)")
		executeTypedWant(t, s, `let mut n=0; [1,2;3,4].map(fn(x){n=n*10+x;x}); n`, "1234")
		executeTypedWant(t, s, `let words=[1,2;].map(fn(x){string(x)}); words.get(0,1)`, "Some(2)")
		executeTypedWant(t, s, `[1;].map(fn(x){none()}).get(0,0)`, "Some(None)")
		executeTypedWant(t, s, `[1;].map(fn(x){err("bad")}).get(0,0)`, "Some(Err(bad))")
		executeTypedWant(t, s, `let mut state=1; let set=fn(){state=42}; let callbacks=[set;set].map(fn(x){x}); callbacks.get(0,0).unwrapOr(set)(); state`, "42")
		executeTypedWant(t, s, `let mut calls=0;`, "0")
		typedFailureWant(t, s, `[1,2;3,4].map(fn(x){calls+=1; 1/(x-2)})`, "division by zero")
		executeTypedWant(t, s, "calls", "2")
	}
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, `[1;2].map(fn(a:i64,b:i64){a+b})`, "callback")
	typedFailureWant(t, s, `[1;2].filter(fn(x){true})`, "requires Array")
}
