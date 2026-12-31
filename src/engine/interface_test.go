package engine

import "testing"

func TestConstrainedGenericMethodsAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Reader{read(self)->i64};", "()")
	// Define and capture the generic function before any implementation.
	executeTypedWant(t, s, "let read=fn<T:Reader>(x:T)->i64{x.read()}; let relay=fn<T:Reader>(x:T)->i64{read(x)}; ()", "()")
	executeTypedWant(t, s, "struct P{x:i64}; impl P: Reader {read(self){self.x}}; let p=P{x:42}; p.read()", "42")
	executeTypedWant(t, s, "enum E{Empty,Value(i64)}; impl E: Reader {read(self){match self{E.Empty=>0,E.Value(n)=>n}}}; (read(p),read<E>(E.Value(21)),relay(p))", "(42, 21, 42)")
	executeTypedWant(t, s, "let alias=read; alias(p)", "42")
	executeTypedWant(t, s, "let f:fn(P)->i64=read; f(p)", "42")
	executeTypedWant(t, s, "[p,p].map(read)", "[42, 42]")
	executeTypedWant(t, s, "let use=fn(f:fn<T:Reader>(T)->i64)->i64{f(p)}; use(read)", "42")
	executeTypedWant(t, s, "let keep=fn<T:Reader>(x:T)->T{x.read();x}; keep(p)", "P {x: 42}")
	typedFailureWant(t, s, "read(1)", "does not satisfy interface Reader")
	executeTypedWant(t, s, "read(p)", "42")
}

func TestConstraintMethodsEvaluateReceiverAndArgumentsOnce(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Scaler{scale(self, p1: i64)->i64}; let call=fn<T:Scaler>(x:T,n:i64)->i64{x.scale(n)}; let mut count=0; struct P{x:i64}; impl P: Scaler {scale(self,n){count=count*10+3;self.x*n}}; let make=fn()->P{count=count*10+1;P{x:21}}; let arg=fn()->i64{count=count*10+2;2}; call(make(),arg())", "42")
	executeTypedWant(t, s, "count", "123")
	executeTypedWant(t, s, "let count=0; call(make(),arg()); count", "0")
	executeTypedWant(t, s, "let rec=fn<T:Scaler>(x:T,n:i64)->i64{if(n==0){x.scale(2)}else{rec<T>(x,n-1)}}; rec(P{x:21},3)", "42")
	executeTypedWant(t, s, "let twice=macro(x){x+x}; struct Q{x:i64}; impl Q: Scaler {scale(self,n){twice(self.x)*n}}; call(Q{x:7},3)", "42")
}

func TestConstraintRegistryAndExecutedMethods(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "interface Reader{read(self)->i64}; let read=fn<T:Reader>(x:T)->i64{x.read()}; struct P{x:i64}; let p=P{x:42}; ()", "()")
	typedFailureWant(t, s, "1/0; impl P: Reader {read(self){self.x}};", "division by zero")
	typedFailureWant(t, s, "read(p)", "missing explicit impl")
	executeTypedWant(t, s, "impl P: Reader {read(self){self.x}}; read(p)", "42")
	typedFailureWant(t, s, "impl P: Reader {read(self){0}}", "duplicate impl")
	executeTypedWant(t, s, "read(p)", "42")
	typedFailureWant(t, s, "interface Wrong{bad(self)->Missing}", "unknown or unsupported type")
	typedFailureWant(t, s, "let f=fn<T:Wrong>(x:T)->T{x}", "unknown interface constraint")
	typedFailureWant(t, NewSession(Options{}), "interface Reader{read(self)->i64}", "type declarations require static checking")
	other := NewSession(Options{Typed: true})
	executeTypedWant(t, other, "interface Reader{read(self)->i64}; let read=fn<T:Reader>(x:T)->i64{x.read()}; struct P{x:i64}; ()", "()")
	typedFailureWant(t, other, "read(P{x:42})", "missing explicit impl")
}
