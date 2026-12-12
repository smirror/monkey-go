package engine

import "testing"

func TestDynamicRefAndGenericModuleBoundaries(t *testing.T){
	files:=memoryModules{
		"lib.mk":`interface Reader{read(self)->i64}; struct Number{value:i64}; impl Number:Reader{read(self){self.value}}; struct Box[T]{value:T}; impl[T:Reader] Box[T]:Reader{read(self){self.value.read()}}; fn make(n:i64)->Number{new Number{value:n}}; fn pack(n:i64)->dyn Reader{make(n)}; fn box[T](x:T)->Box[T]{new Box[T]{value:x}}; {"Reader":Reader,"Number":Number,"Box":Box,"make":make,"pack":pack,"box":box}`,
		"other.mk":`interface Reader{read(self)->i64}; {"Reader":Reader}`,
	}
	s:=NewSession(Options{Typed:true,Modules:ModuleOptions{Source:files}})
	executeTypedWant(t,s,`let lib=import("lib.mk"); let a:dyn lib.Reader=lib.box(lib.make(42)); (a.read(),lib.pack(21).read())`,"(42, 21)")
	executeTypedWant(t,s,`let cell:Ref[dyn lib.Reader]=ref(lib.make(1)); let aliasCell=cell; let old=cell.read(); aliasCell.write(lib.box(lib.make(42))); (old.read(),cell.read().read())`,"(1, 42)")
	executeTypedWant(t,s,`fn relay[T:lib.Reader](x:T)->dyn lib.Reader{x}; relay(cell.read()).read()`,"42")
	executeTypedWant(t,s,`let b:dyn lib.Reader=lib.box(cell.read()); b.read()`,"42")
	typedFailureWant(t,s,`let bad:dyn lib.Reader=lib.box(true)`,"does not satisfy interface Reader")
	typedFailureWant(t,s,`let concrete=ref(lib.make(1)); let erased:Ref[dyn lib.Reader]=concrete`,"cannot assign")
	executeTypedWant(t,s,`let other=import("other.mk"); ()`,"()")
	typedFailureWant(t,s,`let wrong:dyn other.Reader=cell.read()`,"cannot assign")
}
