package engine

import "testing"

func TestPublicInherentMembers(t *testing.T) {
	files := memoryModules{
		"lib.mk":   `struct Box<T>{value:T};impl Box { of(value:T)->Box<T>{Box<T>{value:value}} get(self)->T{self.value} const CAPACITY:i64=6*7; };struct P{x:i64};let offset=40;impl P { answer()->i64{offset+2} id<T>(x:T)->T{x} const DEFAULT=42; };{"Box":Box,"P":P}`,
		"other.mk": `struct P{x:i64};impl P {const DEFAULT=9;};{"P":P}`,
		"re.mk":    `import lib as lib;{"answer":lib.P.answer,"make":lib.Box<i64>.of,"cap":lib.Box<i64>.CAPACITY}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib;import other as other;(lib.P.answer(),lib.P.DEFAULT,other.P.DEFAULT,lib.P.id<String>("x"))`, "(42, 42, 9, x)")
	executeTypedWant(t, s, `(lib.Box.of(42).get(),lib.Box<i64>.CAPACITY,lib.Box<Bool>.CAPACITY,lib.Box.CAPACITY)`, "(42, 42, 42, 42)")
	executeTypedWant(t, s, `let make=lib.Box<i64>.of;make(23).get()`, "23")
	executeTypedWant(t, s, `import re as re;(re.answer(),re.make(42).get(),re.cap)`, "(42, 42, 42)")
	executeTypedWant(t, s, `let local=lib;let f=local.P.id; (local.P.DEFAULT,f(42))`, "(42, 42)")
}

func TestClosedGenericOwnerConstant(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T>{value:T};impl Box{const LIMIT:i64=21*2;}; (Box.LIMIT,Box<i64>.LIMIT,Box<String>.LIMIT)`, "(42, 42, 42)")
	typedFailureWant(t, s, `impl Box{const BAD:T=1;}`, "cannot assign i64 to T")
}
func TestOwnerConstantAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T>{value:T};()`, "()")
	executeTypedWant(t, s, `impl Box{const EMPTY:Array<T>=[];}`, "()")
	typedFailureWant(t, s, `Box.EMPTY`, "explicit owner type arguments")
	typedFailureWant(t, s, `let invalid:Array<Bool>=Box<i64>.EMPTY`, "cannot assign")
	executeTypedWant(t, s, `impl Box{const COPY=Box<T>.EMPTY;};let xs:Array<Bool>=Box<Bool>.COPY;xs`, "[]")
}
