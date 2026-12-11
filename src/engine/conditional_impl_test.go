package engine

import "testing"

func TestConditionalImplExecution(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,`interface Reader{read(self)->i64}; struct Number{value:i64}; impl Number:Reader{read(self){self.value}}; struct Box[T]{value:T}; impl[T:Reader] Box[T]:Reader{read(self){self.value.read()}}; fn read[R:Reader](x:R)->i64{x.read()}; let n=new Number{value:42}; read(new Box{value:n})`,"42")
	executeTypedWant(t,s,`(read(new Box{value:new Box{value:n}}),new Box{value:n}.read())`,"(42, 42)")
	executeTypedWant(t,s,`fn relay[T:Reader](x:T)->i64{read(new Box{value:x})}; relay(n)`,"42")
	typedFailureWant(t,s,`new Box{value:true}.read()`,"does not satisfy interface Reader")
	typedFailureWant(t,s,`read(new Box{value:new Box{value:true}})`,"does not satisfy interface Reader")
	typedFailureWant(t,s,`fn bad[T](x:T){read(new Box{value:x})}`,"cannot infer a type satisfying interface Reader")
	executeTypedWant(t,s,`read(new Box{value:n})`,"42")
}
func TestConditionalImplModule(t *testing.T){
	files:=memoryModules{"lib.mk":`interface Reader{read(self)->i64}; struct Number{value:i64}; impl Number:Reader{read(self){self.value}}; struct Box[T]{value:T}; impl[T:Reader] Box[T]:Reader{read(self){self.value.read()}}; fn make()->Number{new Number{value:42}}; fn box[T](x:T)->Box[T]{new Box[T]{value:x}}; {"Reader":Reader,"Number":Number,"Box":Box,"make":make,"box":box}`}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); fn read[R:lib.Reader](x:R){x.read()}; (read(lib.box(lib.make())),lib.box(lib.make()).read())`,"(42, 42)")
	typedFailureWant(t,s,`read(lib.box(true))`,"does not satisfy interface Reader")
	typedFailureWant(t,s,`lib.box(true).read()`,"does not satisfy interface Reader")
	executeTypedWant(t,s,`read(lib.box(lib.box(lib.make())))`,"42")
}
