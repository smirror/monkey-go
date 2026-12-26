package engine

import (
	"monkey-go/src/object"
	"testing"
)

func TestValueSliceInterpreterParity(t *testing.T) {
	for _, typed := range []bool{false, true} {
		for _, mode := range []object.ArrayStorageMode{object.BoxedArrays, object.ChunkedArrays, object.PackedArrays, object.AdaptiveArrays} {
			s := NewSession(Options{Typed: typed, ExperimentalArrayStorage: mode})
			executeTypedWant(t, s, "let mut a=[1,2,3,4]; let mut b=a[1:3]; a[1]=99; b[1]=42; (a,b)", "([1, 99, 3, 4], [2, 42])")
			executeTypedWant(t, s, "(a[:2],a[-2:],a[3:1],a[-999:999],a[:])", "([1, 99], [3, 4], [], [1, 99, 3, 4], [1, 99, 3, 4])")
			executeTypedWant(t, s, "\"a日本🙂z\"[1:-1]", "日本🙂")
			executeTypedWant(t, s, "let mut state=1; let read=fn(){state}; let callbacks=[read,read][:]; state=42; callbacks.get(0).unwrapOr(read)()", "42")
			executeTypedWant(t, s, "let mut n=0; let receiver=fn(){n=n*10+1;[1,2,3]}; let lo=fn(){n=n*10+2;0}; let hi=fn(){n=n*10+3;2}; (receiver()[lo():hi()],n)", "([1, 2], 123)")
			executeTypedWant(t, s, "let section=macro(x,l,h){x[l:h]}; section(a,1,3)", "[99, 3]")
			executeTypedWant(t, s, "a[1:][0]", "99")
		}
	}
}

func TestTypedSliceDiagnosticsAndPropagation(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let xs:Array<i64>=[][:]; xs", "[]")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<Array<i64>>{some([1,2,3][x?:])}; f(none())", "None")
	executeTypedWant(t, s, "f(some(1))", "Some([2, 3])")
	executeTypedWant(t, s, "let f=fn()->i64{[1,2][if(true){return 42}else{0}:];0}; f()", "42")
	typedFailureWant(t, s, "[1,2][true:]", "cannot assign Bool to i64")
	typedFailureWant(t, s, "42[:]", "cannot slice")
	typedFailureWant(t, s, "[1;2][:]", "cannot slice")
	typedFailureWant(t, s, "let mut a=[1,2]; a[:]=[3]", "left side of assignment")
}

func TestUncheckedSliceFailuresAndShortCircuit(t *testing.T) {
	s := NewSession(Options{})
	typedFailureWant(t, s, "[1,2][true:]", "slice endpoint must be i64")
	typedFailureWant(t, s, "42[:]", "cannot slice")
	executeTypedWant(t, s, "let mut n=0; n", "0")
	typedFailureWant(t, s, "[1,2][1/0:n+=1]", "division by zero")
	executeTypedWant(t, s, "n", "0")
	executeTypedWant(t, s, "let f=fn(){[1,2][if(true){return 42}else{0}:];0}; f()", "42")
}
