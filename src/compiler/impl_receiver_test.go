package compiler_test

import "testing"

func TestImplReceiverParity(t *testing.T) {
	assertDestructureParity(t, `interface Reader { read(self) -> i64 }
struct Number { value: i64 }
impl Number: Reader { fn read(self) { self.value } }
struct Box<T> { value: T }
impl Box<i64> {
    fn twice(self) -> i64 { self.value * 2 }
    plus(self, n: i64) -> i64 { self.value + n }
}
impl<U: Reader> Box<U> {
    readInner(self) -> i64 { self.value.read() }
}
(Box{value: 21}.twice(), Box{value: Number{value: 42}}.readInner())`)
	assertDestructureParity(t, `struct Box<T> { value: T }
impl Box { const N = 42; fn of(x:T) -> Box<T> { Box<T>{value:x} } }
impl<U> Box<U> { fn pair<V>(self, x:V) -> Tuple<U,V> { (self.value,x) } }
impl Box<i64> { set(mut self, x:i64) -> Box<i64> { self.value=x; self } }
let b=Box.of(1); let set=b.set; (set(Box.N).pair(true), b.value)`)
	assertDestructureParity(t, `struct Pt { x: i64 }
impl Pt { fn get(self: Pt) { self.x } read(self) { self.x } }
let p=Pt{x:42}; (Pt.get(p), p.read())`)
}
