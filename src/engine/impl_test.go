package engine

import "testing"

func TestExplicitImplExecutionAndReconciliation(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Reader{read(self)->i64}; interface Other{read(self)->i64}; struct P{x:i64}; method P.read(self){self.x}; let p=P{x:42}; fn read<T:Reader>(x:T){x.read()}; ()", "()")
	typedFailureWant(t, s, "read(p)", "missing explicit impl")
	typedFailureWant(t, s, "1/0; impl P: Reader {}", "division by zero")
	typedFailureWant(t, s, "read(p)", "missing explicit impl")
	executeTypedWant(t, s, "impl P: Reader {}; read(p)", "42")
	typedFailureWant(t, s, "impl P: Reader {}", "duplicate impl")
	executeTypedWant(t, s, "fn other<T:Other>(x:T){x.read()}; impl P: Other {}; (read(p),other(p))", "(42, 42)")
}

func TestImplContextualSignatureExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Scaler{scale(self, p1: i64)->i64}; struct P{x:i64}; impl P: Scaler {scale(self,n){self.x*n}}; fn scale<T:Scaler>(x:T,n:i64){x.scale(n)}; scale(P{x:21},2)", "42")
	typedFailureWant(t, NewSession(Options{}), "impl P: Scaler {}", "type declarations require static checking")
}
