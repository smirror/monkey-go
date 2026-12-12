package engine

import "testing"

func TestDynamicInterfaceValues(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"interface Reader{read(self)->i64}; struct A{x:i64}; impl A:Reader{read(self){self.x}}; struct B{x:i64}; impl B:Reader{read(self){self.x*2}}; let a:dyn Reader=new A{x:20}; let b:dyn Reader=new B{x:11}; (a.read(),b.read())","(20, 22)")
	executeTypedWant(t,s,"let readers:Array[dyn Reader]=[new A{x:20},new B{x:11}]; readers.map(fn(r){r.read()})","[20, 22]")
	executeTypedWant(t,s,"fn read[T:Reader](r:T)->i64{r.read()}; (read(a),read(b),read(new A{x:42}))","(20, 22, 42)")
	executeTypedWant(t,s,"let mut cell:dyn Reader=new A{x:1}; let old=cell; cell=new B{x:21}; (old.read(),cell.read())","(1, 42)")
	typedFailureWant(t,s,"let bad:dyn Reader=1","cannot assign")
	typedFailureWant(t,s,"struct C{x:i64}; let bad:dyn Reader=new C{x:1}","missing explicit impl")
	typedFailureWant(t,s,"a.x","unknown field")
}
