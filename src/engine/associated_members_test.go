package engine

import "testing"

func TestAssociatedFunctionsAndConstants(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; impl P { make(x:i64)->P{new P{x:x}} const DEFAULT:i64=6*7; }; P.make(P.DEFAULT).x", "42")
	executeTypedWant(t, s, "let factory=P.make;factory(7).x", "7")
	executeTypedWant(t, s, "alias Point=P; Point.DEFAULT", "42")
	executeTypedWant(t, s, "impl P { sum(n:i64)->i64{if(n==0){0}else{n+P.sum(n-1)}} };P.sum(9)", "45")
	executeTypedWant(t, s, "impl P { make(self)->i64{self.x} }; (P.make(3).x, new P{x:4}.make())", "(3, 4)")
	typedFailureWant(t, s, "impl P { const DEFAULT=0; }", "duplicate associated member")
	typedFailureWant(t, s, "impl Point { const X=0; }", "not an alias")
	typedFailureWant(t, s, "P.DEFAULT=3", "cannot assign to type member")
	typedFailureWant(t, s, "enum E{A}; impl E { A()->i64{0} }", "conflicts with variant")
	executeTypedWant(t, s, "P.DEFAULT", "42")
}

func TestInherentImplInheritsOwnerParameters(t *testing.T) {
	s := NewSession(Options{Typed: true})
	// The type and impl intentionally occur in separate REPL submissions.
	executeTypedWant(t, s, "struct Box[T]{value:T}; ()", "()")
	executeTypedWant(t, s, "impl Box { of(value:T)->Box[T]{new Box[T]{value:value}} get(self)->T{self.value} }", "()")
	executeTypedWant(t, s, "Box.of(42).get()", "42")
	executeTypedWant(t, s, "Box.of(true).get()", "true")
	executeTypedWant(t, s, "Box[i64].of(23).get()", "23")
	executeTypedWant(t, s, "let factory=Box[i64].of; factory(7).get()", "7")
	executeTypedWant(t, s, "impl Box { convert[U](x:T, f:fn(T)->U)->Box[U]{new Box[U]{value:f(x)}} }; Box[i64].convert[Bool](1,fn(x){x==1}).get()", "true")
	typedFailureWant(t, s, "impl Box[i64] { zero()->i64{0} }", "without type arguments")
	typedFailureWant(t, s, "impl Box { bad[T](x:T)->T{x} }", "invalid or reserved type parameter")
}

func TestAssociatedMemberExecutionBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; ()", "()")
	typedFailureWant(t, s, "1/0; impl P { unexecuted()->i64{42} }", "division by zero")
	executeTypedWant(t, s, "impl P { unexecuted()->i64{43} };P.unexecuted()", "43")
	typedFailureWant(t, NewSession(Options{}), "impl P { f()->i64{42} }", "type declarations require static checking")
}

func TestInherentImplRejectsOldAssociatedSyntax(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; ()", "()")
	typedFailureWant(t, s, "fn P.f()->i64{42}", "expected")
	typedFailureWant(t, s, "const P.X=42", "expected")
	typedFailureWant(t, s, "if(true){impl P { f()->i64{42} }}", "direct top-level")
}
