package engine

import "testing"

func TestComputedTypeApplicationOrder(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let mut n=0;
fn make()->fn<T>(T)->T{n=n*10+1;fn<U>(x:U)->U{x}}
fn arg(){n=n*10+2;42}
let value=make()<i64>(arg()); (n,value)`, "(12, 42)")
	typedFailureWant(t, s, `make()<i64>(true)`, "cannot assign")
	typedFailureWant(t, s, `make()<i64, Bool,>(1)`, "type arguments")
	typedFailureWant(t, s, `let fs=[make()];fs[0]<String>("a")`, "handle None")
	typedFailureWant(t, s, `arg()<i64>(0)`, "generic callable")
	executeTypedWant(t, s, `n`, "12")
}
