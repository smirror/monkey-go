package engine

import "testing"

func TestReturnedGenericCallableAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let make = fn()->fn[T](T)->T { fn[U](x: U)->U { x } }; let f = make(); f[i64](42)", "42")
	executeTypedWant(t, s, "f[f64](1)", "1.0")
	executeTypedWant(t, s, "f[String](\"text\")", "text")
	typedFailureWant(t, s, "f[String](1)", "cannot assign i64 to String")
	executeTypedWant(t, s, "f[Bool](true)", "true")
}

func TestReturnedLazyCallableRetainsReturnBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let make = fn()->fn[T](lazy T)->T { fn[U](lazy x: U)->U { x } }; let f = make(); f[i64](if (true) { return 42; } else { 0 })", "42")
}
