package engine

import "testing"

func TestTypedTuplePatternAndClosure(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let make = fn(t: Tuple[i64,Bool])->fn()->i64 { match t { (x,_) => fn() { x } } }; let f = make((42,true)); f()", "42")
	typedFailureWant(t, s, "match (true,false) { (true,true) => 1 }", "non-exhaustive")
	executeTypedWant(t, s, "f()", "42")
}
