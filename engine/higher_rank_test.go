package engine

import "testing"

func TestHigherRankExecutionAndState(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let id = fn[T](x: T)->T { x }; let use = fn(f: fn[U](U)->U)->String { f(1); f(\"text\") }; use(id)", "text")
	executeTypedWant(t, s, "let make = fn()->fn[T](T)->T { fn[U](x: U)->U { x } }; let f: fn[T](T)->T = make(); f(42)", "42")
	executeTypedWant(t, s, "f[String](\"new\")", "new")
	executeTypedWant(t, s, "let alias = id; alias(1); alias(\"text\")", "text")
	typedFailureWant(t, s, "use(fn(x: i64)->i64 { x })", "cannot assign")
	executeTypedWant(t, s, "use(alias)", "text")
}
