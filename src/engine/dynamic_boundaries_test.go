package engine

import "testing"

func TestDynamicValueAndGenericModuleBoundaries(t *testing.T) {
	files := memoryModules{
		"lib.mk":   `interface Reader{read(self)->i64}; struct Number{value:i64}; impl Number:Reader{read(self){self.value}}; struct Box<T>{value:T}; impl<T:Reader> Box<T>:Reader{read(self){self.value.read()}}; fn make(n:i64)->Number{Number{value:n}}; fn pack(n:i64)->dyn Reader{make(n)}; fn box<T>(x:T)->Box<T>{Box<T>{value:x}}; {"Reader":Reader,"Number":Number,"Box":Box,"make":make,"pack":pack,"box":box}`,
		"other.mk": `interface Reader{read(self)->i64}; {"Reader":Reader}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; let a:dyn lib.Reader=lib.box(lib.make(42)); (a.read(),lib.pack(21).read())`, "(42, 21)")
	executeTypedWant(t, s, `let mut current:dyn lib.Reader=lib.make(1); let old=current; current=lib.box(lib.make(42)); (old.read(),current.read())`, "(1, 42)")
	executeTypedWant(t, s, `fn relay<T:lib.Reader>(x:T)->dyn lib.Reader{x}; relay(current).read()`, "42")
	executeTypedWant(t, s, `let b:dyn lib.Reader=lib.box(current); b.read()`, "42")
	typedFailureWant(t, s, `let bad:dyn lib.Reader=lib.box(true)`, "does not satisfy interface Reader")
	typedFailureWant(t, s, `let concrete=[lib.make(1)]; let erased:Array<dyn lib.Reader>=concrete`, "cannot assign")
	executeTypedWant(t, s, `import other as other; ()`, "()")
	typedFailureWant(t, s, `let wrong:dyn other.Reader=current`, "cannot assign")
}
