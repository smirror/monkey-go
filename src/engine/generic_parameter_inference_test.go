package engine

import "testing"

func TestGenericParameterInferenceAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "fn id<T>(x)->T{x}; ()", "()")
	executeTypedWant(t, s, "(id(42),id<String>(\"text\"))", "(42, text)")
	executeTypedWant(t, s, "fn apply<T>(f:fn(T)->T,x){f(x)}; apply(fn(n:i64){n+1},41)", "42")
	typedFailureWant(t, s, "fn id<T>(x){x}", "cannot infer generic parameter type")
	executeTypedWant(t, s, "id(42)", "42")
	typedFailureWant(t, s, "id<i64>(true)", "cannot assign")
	executeTypedWant(t, s, "id(true)", "true")
}
