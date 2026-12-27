package engine

import "testing"

func TestImplReceiverPatternsAcrossSubmissions(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `struct Box<T> { value: T }
impl Box { const DEFAULT = 42; fn of(x:T) -> Box<T> { Box<T>{value:x} } }`, "()")
	executeTypedWant(t, s, `impl Box<i64> {
    fn twice(self) -> i64 { self.value * 2 }
    plus(self, x:i64) -> i64 { self.twice() + x }
}`, "()")
	executeTypedWant(t, s, `impl Box<String> { twice(self) { self.value.len() * 2 } }
impl<U> Box<U> { fn pair<V>(self, x:V) -> Tuple<U,V> { (self.value, x) } }
let plus = Box.of(20).plus;
(plus(2), Box.of("abc").twice(), Box.of(true).pair(Box.DEFAULT))`, "(42, 6, (true, 42))")
	typedFailureWant(t, s, `Box.of(true).twice()`, "unknown field twice")
	typedFailureWant(t, s, `impl Box { twice(self) { 0 } }`, "duplicate method")
	typedFailureWant(t, s, `method Box<i64>.plus(self) { 0 }`, "duplicate method")
	typedFailureWant(t, s, `impl<A,B> Box<A> { f(self) { 0 } }`, "unused parameters")
	executeTypedWant(t, s, `Box.of(21).twice()`, "42")
}

func TestImplBoundDoesNotRegisterConformance(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `interface Reader { read(self) -> i64 }
struct P { x: i64 }
impl P: Reader { fn read(self) { self.x } }
struct Box<T> { value: T }
impl<U: Reader> Box<U> { fn read(self) -> i64 { self.value.read() } }
fn use<R: Reader>(r: R) -> i64 { r.read() }
let boxed = Box{value: P{x: 42}}
boxed.read()`, "42")
	typedFailureWant(t, s, `Box{value:true}.read()`, "does not satisfy interface Reader")
	typedFailureWant(t, s, `use(boxed)`, "missing explicit impl")
	executeTypedWant(t, s, `impl Box<P>: Reader {}; use(boxed)`, "42")
}

func TestExplicitImplMethodsExportWithOwner(t *testing.T) {
	files := memoryModules{"lib.mk": `export struct Box<T>{value:T}
impl Box<i64> { fn twice(self) { self.value * 2 } }
impl<U> Box<U> { valueOf(self) -> U { self.value } }
export fn make<T>(value:T)->Box<T>{Box<T>{value:value}}`}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `let lib=import("lib.mk"); (lib.make(21).twice(),lib.make(true).valueOf())`, "(42, true)")
	typedFailureWant(t, s, `lib.make(true).twice()`, "unknown field twice")
}
