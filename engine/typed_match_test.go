package engine

import "testing"

func TestTypedPatternExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let x: Option[i64] = some(42); match x { Some(v) => v, None => 0 }", "42")
	executeTypedWant(t, s, "let r: Result[i64,String] = err(\"error\"); match r { Ok(v) => v, Err(e) => len(e) }", "5")
	executeTypedWant(t, s, "let f = fn(x: Option[i64]) -> fn()->i64 { match x { Some(v) => fn() { v }, None => fn() { 0 } } }; let get = f(some(42)); get()", "42")
	typedFailureWant(t, s, "match x { Some(v) => v }", "non-exhaustive")
	typedFailureWant(t, s, "v", "identifier not found")
}
