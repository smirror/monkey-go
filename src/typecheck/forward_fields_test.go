package typecheck_test

import "testing"

func TestForwardCompositeFields(t *testing.T) {
	checkType(t, `struct A{next:Array<Option<B>>};struct B{parent:Option<A>}; A{next:[]}`, "A")
	checkType(t, `struct Node{next:Option<Node>}; Node{next:none()}`, "Node")
	checkType(t, `struct Box<T>{value:T}; let a:Array<Box<i64>>=[]; a`, "Array<Box<i64>>")
	checkType(t, `struct A{f:fn(lazy i64)->i64}; A{f:fn(lazy x:i64)->i64{x}}`, "A")
	reject(t, `struct A{next:A}`, "cannot construct a finite value")
	reject(t, `struct A{next:Option<Missing>}`, "unknown or unsupported type")
	reject(t, `struct A{next:B}; type Barrier i64; struct B{x:i64}`, "unknown or unsupported type")
}
