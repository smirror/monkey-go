package engine

import "testing"

func TestImplicitContractOwnerUsesDeclaredBinders(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Reader{read(self)->i64};struct Box[T]{value:T};()", "()")
	executeTypedWant(t, s, "method[T] Box[T].get(self)->T{self.value};impl Box:Reader { read(self){42} };()", "()")
	executeTypedWant(t, s, "fn read[R:Reader](x:R)->i64{x.read()}; (read(Box{value:true}),Box{value:7}.get())", "(42, 7)")
	typedFailureWant(t, s, "impl[T] Box[T]:Reader { read(self){0} }", "duplicate impl")
}

func TestImplicitContractOwnerReusesMethods(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Reader{read(self)->i64};struct Pair[A,B]{first:A,second:B};method[A,B] Pair[A,B].read(self)->i64{42};impl Pair:Reader{};fn use[T:Reader](x:T){x.read()};use(Pair{first:true,second:1})", "42")
}
