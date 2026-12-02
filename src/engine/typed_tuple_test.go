package engine

import "testing"

func TestTypedTupleExecutionAndPersistence(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let pair = fn[T](x: T)->Tuple[T,Bool] { (x,true) }; pair(42)[0] + 1", "43")
	executeTypedWant(t, s, "let t: Tuple[f64,String] = (42,\"x\"); t", "(42.0, x)")
	executeTypedWant(t, s, "get(t,-1)", "Some(x)")
	executeTypedWant(t, s, "let pairMacro = macro(v) { (v, v) }; pairMacro(t[0])", "(42.0, 42.0)")
	typedFailureWant(t, s, "let t: Tuple[f64,String] = (1,true);", "cannot assign Bool to String")
	executeTypedWant(t, s, "t[1]", "x")
}
