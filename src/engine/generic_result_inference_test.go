package engine

import "testing"

func TestGenericInferredResultsAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "fn id[T](x:T){x}; ()", "()")
	executeTypedWant(t, s, "id(42)", "42")
	executeTypedWant(t, s, "id[String](\"text\")", "text")
	executeTypedWant(t, s, "fn wrap[T](x:T){some(x)}; wrap(42).unwrapOr(0)", "42")
	executeTypedWant(t, s, "interface Reader{method read()->i64}; fn read[T:Reader](x:T){x.read()}; ()", "()")
	executeTypedWant(t, s, "struct P{x:i64}; impl P: Reader {method read(self){self.x}}; read(new P{x:42})", "42")
	typedFailureWant(t, s, "fn id[T](x:T){id(x)}", "cannot infer generic result type")
	executeTypedWant(t, s, "id(42)", "42")
	typedFailureWant(t, s, "read(1)", "does not satisfy interface Reader")
	executeTypedWant(t, s, "read(new P{x:42})", "42")
}
