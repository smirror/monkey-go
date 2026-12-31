package engine

import (
	"testing"
)

func TestIntrinsicMethodChainsAndIsolation(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let xs=[3,1,2]; xs.map(fn(x){x*2}).filter(fn(x){x>2}).sort()", "[4, 6]")
	executeTypedWant(t, s, "xs", "[3, 1, 2]")
	executeTypedWant(t, s, "let m=[1,2;3,4]; m.get(1,-1).unwrapOr(0)", "4")
	executeTypedWant(t, s, "m.shape()", "[2, 2]")
	executeTypedWant(t, s, "m.toArray().toMatrix()", "Ok([1, 2; 3, 4])")
	executeTypedWant(t, s, "let get=fn(x:i64,y:i64){x+y}; get(1,2)", "3")
	executeTypedWant(t, s, "m.get(0,1)", "Some(2)")
	executeTypedWant(t, s, "struct Reader{value:i64}; method Reader.read(self){self.value}; Reader{value:42}.read()", "42")
	executeTypedWant(t, s, "\" a,b \".trim().split(\",\")", "[a, b]")
	executeTypedWant(t, s, "err(\"bad\").orElse(fn(e){ok(e.len())})", "Ok(3)")
}

func TestReceiverMethodEvaluationAndPropagation(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut n=0; let make=fn()->Array<i64>{n+=1; [42]}; let index=fn()->i64{n=n*10+2;0}; make().get(index()).unwrapOr(0)", "42")
	executeTypedWant(t, s, "n", "12")
	executeTypedWant(t, s, "let f=fn(x:Option<i64>)->Option<i64>{[42].get(x?)}; f(none())", "None")
	executeTypedWant(t, s, "f(some(0))", "Some(42)")
}

func TestIntrinsicMethodsAreNotFreeFunctions(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		for _, tc := range []struct{ source, name string }{
			{"get([1],0)", "get"}, {"len([1])", "len"},
			{"map([1],fn(x){x})", "map"}, {"to_array([1;])", "to_array"},
			{"write_ref(1,2)", "write_ref"}, {"is_some(none())", "is_some"},
			{"let f=get;", "get"}, {"let f=contains;", "contains"},
			{"let f=remove;", "remove"}, {"let f=merge;", "merge"},
			{"let f=zip;", "zip"}, {"let f=enumerate;", "enumerate"}, {"let f=flatMap;", "flatMap"},
		} {
			typedFailureWant(t, s, tc.source, "identifier not found: "+tc.name)
		}
		executeTypedWant(t, s, "let len=fn(x){x}; len(42)", "42")
		executeTypedWant(t, s, "[1,2].len()", "2")
	}
}

func TestIntrinsicMethodRejections(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, "[1,2].unknown()", "unknown method unknown")
	typedFailureWant(t, s, "[1,2].get(true)", "cannot assign Bool to i64")
	typedFailureWant(t, s, "let m=[1;2]; m.get(0)", "exactly two coordinates")
	typedFailureWant(t, s, "(1).write(2)", "unknown method write")
	typedFailureWant(t, s, "let f=[1].get;", "unknown field get")
	executeTypedWant(t, s, "struct Holder{get:fn(i64)->i64}; let h=Holder{get:fn(x:i64){x+1}}; h.get(41)", "42")
}

func TestRemovedSequenceConversions(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		typedFailureWant(t, s, "[1;2].toNestedArray()", "unknown method toNestedArray")
		typedFailureWant(t, s, "[1;2].toTensor()", "unknown method toTensor")
		executeTypedWant(t, s, "[1;2].toArray().toMatrix()", "Ok([1; 2])")
	}
}
