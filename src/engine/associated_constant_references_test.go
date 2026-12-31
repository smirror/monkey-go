package engine

import (
	"monkey-go/src/object"
	"testing"
)

func TestLocalAssociatedConstantReferences(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; impl P { const A:i64=40; const B=P.A+2; }; const C=P.B; C", "42")
	executeTypedWant(t, s, "const D=P.A+2; D", "42")
	executeTypedWant(t, s, "struct Box<T>{value:T}; impl Box { const N:i64=21; }; const E=Box<i64>.N+Box<Bool>.N; E", "42")
	executeTypedWant(t, s, "fn local()->i64{const v=P.A+2;v};local()", "42")
	executeTypedWant(t, s, "const yes=if false{1/0}else{P.B};yes", "42")
	// Host mutation cannot alter the folded snapshot.
	r := executeTypedWant(t, s, "P.A", "40")
	r.Value.(*object.Integer).Value = 99
	executeTypedWant(t, s, "const snapshot=P.A+2;snapshot", "42")
}

func TestAssociatedConstantReferenceRejection(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; impl P { const A=42; read()->i64{42} }; let p=P{x:42}; ()", "()")
	typedFailureWant(t, s, "const bad=p.x", "previously declared associated constants")
	typedFailureWant(t, s, "const bad=P.read", "previously declared associated constants")
	typedFailureWant(t, s, "const bad=if true{42}else{p.x}", "previously declared associated constants")
	typedFailureWant(t, s, "impl P { const NEXT=P.LATER; const LATER=42; }", "previously declared associated constants")
	typedFailureWant(t, s, "impl P { const CYCLE=P.CYCLE; }", "previously declared associated constants")
	typedFailureWant(t, s, "1/0; impl P { const SKIPPED=42; }", "division by zero")
	typedFailureWant(t, s, "const bad=P.SKIPPED", "previously declared associated constants")
	executeTypedWant(t, s, "impl P { const SKIPPED=42; }; const good=P.SKIPPED; good", "42")
}
