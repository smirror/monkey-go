package engine

import "testing"

func TestReceiverCheckedLazyFieldExecution(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; method P.f(self,x:i64){self.x+x}; struct Q{f:fn(lazy i64)->i64}; let q=new Q{f:fn(lazy x:i64){42}}; q.f(1/0)", "42")
	executeTypedWant(t, s, "struct Holder{get:fn(lazy i64,i64)->i64}; let h=new Holder{get:fn(lazy x:i64,y:i64){x+x+y}}; let mut n=0; h.get(n+=1,n+=10)", "33")
	executeTypedWant(t, s, "n", "12")
	executeTypedWant(t, s, "let f=fn()->i64{h.get(if(true){return 5;}else{0},32)}; f()", "42")
	executeTypedWant(t, s, "let make=fn()->Q{n+=1;q}; make().f(1/0); n", "13")
	executeTypedWant(t, s, "let n=100; h.get(n+1,1)", "203")
	executeTypedWant(t, s, "new P{x:20}.f(22)", "42")
}

func TestReceiverCheckedMemberModesWithModuleAndConstraint(t *testing.T) {
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: memoryModules{"lib.mk": "struct P{x:i64}; method P.f(self,x:i64){self.x+x}; fn keep(lazy x:i64)->i64{42}; {\"P\":P,\"keep\":keep}"}}})
	executeTypedWant(t, s, "let lib=import(\"lib.mk\"); lib.keep(1/0)", "42")
	executeTypedWant(t, s, "struct Q{f:fn(lazy i64)->i64}; let q=new Q{f:fn(lazy x:i64){42}}; q.f(1/0)", "42")
	executeTypedWant(t, s, "interface Reader{f(self,x:i64)->i64}; struct R{x:i64}; impl R:Reader{f(self,x:i64){self.x+x}}; let read=fn[T:Reader](r:T)->i64{r.f(22)}; read(new R{x:20})", "42")
	executeTypedWant(t, s, "q.f(1/0)", "42")
}

func TestReceiverCheckedArgumentLexicalScope(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct Strict{f:fn(i64)->i64}; let strict=new Strict{f:fn(x:i64){x}}; strict.f(if(true){let visible=42;visible}else{0}); visible", "42")
	executeTypedWant(t, s, "struct Lazy{get:fn(lazy i64)->i64}; let lazyHolder=new Lazy{get:fn(lazy x:i64){x}}; let x=10; lazyHolder.get(if(true){let x=5;x}else{0}); x", "10")
	typedFailureWant(t, s, "lazyHolder.get(if(true){let hidden=5;hidden}else{0}); hidden", "identifier not found: hidden")
	executeTypedWant(t, s, "x", "10")
}
