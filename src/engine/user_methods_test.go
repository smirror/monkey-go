package engine

import "testing"

func TestUserMethodValueSemantics(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; method P.shift(mut self,dx:i64)->P{self.x+=dx;self};", "()")
	executeTypedWant(t, s, "method P.value(self){self.x}; let a=P{x:1}; a.shift(41).value()", "42")
	executeTypedWant(t, s, "a.x", "1")
	executeTypedWant(t, s, "let mut b=a; b=b.shift(41); (a,b)", "(P {x: 1}, P {x: 42})")
	executeTypedWant(t, s, "struct Box{p:P,items:Array<P>,value:i64}; method Box.change(mut self)->Box{self.p=self.p.shift(1);self.items[0].x=42;self.value=7;self}; let box=Box{p:a,items:[a],value:1}; let next=box.change(); (box.p.x,next.p.x,box.items[0],next.items[0],box.value,next.value)", "(1, 2, P {x: 1}, P {x: 42}, 1, 7)")
	executeTypedWant(t, s, "let p:P=a; p.value()", "1")
	executeTypedWant(t, s, "enum E{Idle,Value(i64)}; method E.value(self){match self{E.Idle=>0,E.Value(x)=>x}}; E.Value(42).value()", "42")
}

func TestMethodCallOrderAndLexicalCapture(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; let mut n=0; method P.add(self,v:i64)->i64{n=n*10+3;self.x+v}; let make=fn()->P{n=n*10+1;P{x:20}}; let arg=fn()->i64{n=n*10+2;22}; make().add(arg())", "42")
	executeTypedWant(t, s, "n", "123")
	executeTypedWant(t, s, "let n=0; make().add(arg()); n", "0")
	executeTypedWant(t, s, "method P.sum(self,n:i64)->i64{if(n==0){self.x}else{n+self.sum(n-1)}}; P{x:1}.sum(3)", "7")
	executeTypedWant(t, s, "let add=fn(x:i64){x+100}; P{x:1}.add(2)", "3")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<i64>{some(P{x:1}.add(x?))}; f(none())", "None")
	executeTypedWant(t, s, "f(some(41))", "Some(42)")
}

func TestMethodPersistenceAndRejectedDeclarations(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64}; let p=P{x:42}; p", "P {x: 42}")
	typedFailureWant(t, s, "1/0; method P.value(self){self.x};", "division by zero")
	typedFailureWant(t, s, "p.value()", "unknown field value")
	executeTypedWant(t, s, "method P.value(self){self.x};", "()")
	executeTypedWant(t, s, "p.value()", "42")
	typedFailureWant(t, s, "method P.value(self){0}", "duplicate method")
	executeTypedWant(t, s, "p.value()", "42")
	typedFailureWant(t, s, "method P.bad(self)->i64{true}", "cannot assign Bool to i64")
	typedFailureWant(t, s, "p.bad()", "unknown field bad")
	executeTypedWant(t, s, "method P.bad(self){self.x}; p.bad()", "42")
	typedFailureWant(t, NewSession(Options{}), "method P.f(self){42}", "method declarations require static checking")
	typedFailureWant(t, NewSession(Options{Typed: true}), "p.value()", "identifier not found")
}

func TestBoundMethodPersistence(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "struct P{x:i64};method P.value(self){self.x};let mut p=P{x:42};let f=p.value;()", "()")
	executeTypedWant(t, s, "p.x=0; (f(),p.value())", "(42, 0)")
	typedFailureWant(t, s, "let f=p.unknown", "unknown field unknown")
	executeTypedWant(t, s, "f()", "42")
}

func TestMethodMacroAndTypeOnlySession(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let twice=macro(x){x+x}; struct P{x:i64}; method P.double(self){twice(self.x)}; let p=P{x:21}; p.double()", "42")
	executeTypedWant(t, s, "let call=macro(p){p.double()}; call(p)", "42")
	a := NewTypeSession()
	r := a.Analyze("method.mk", "struct P{x:i64}; method P.value(self){self.x};")
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	r = a.Analyze("method.mk", "P{x:42}.value()")
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
}
