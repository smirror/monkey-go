package engine

import "testing"

func TestSequenceCoordinateForms(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `([42].get([0]),[1,2;3,4].get([1,-1]))`, "(Some(42), Some(4))")
		executeTypedWant(t, s, `let coords=[0]; ([42].get(coords),[1;2].get(coords))`, "(Some(42), None)")
		executeTypedWant(t, s, `let dims=[1,1,1]; match [42;].reshape(dims){Ok(t)=>(t.get(0,0,0),t.get(0,0),t.get([0,0,0])),Err(_)=>(none(),none(),none())}`, "(Some(42), None, Some(42))")
		executeTypedWant(t, s, `let mut n=0; [1;2].get([n+=1,n+=1]); n`, "2")
	}
}

func TestExplicitSequenceTranspose(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `([1,2].transpose([-1]),[1,2;3,4].transpose([0,1]),[1,2;3,4].transpose([1,0]))`, "([1, 2], [1, 2; 3, 4], [1, 3; 2, 4])")
		typedFailureWant(t, s, `[1,2].transpose([1])`, "invalid tensor axis permutation")
		typedFailureWant(t, s, `[1;2].transpose([0,0])`, "invalid tensor axis permutation")
	}
}

func TestKnownCoordinateArity(t *testing.T) {
	s := NewSession(Options{Typed: true})
	typedFailureWant(t, s, `[1,2].get([0,1])`, "requires exactly 1 coordinates")
	typedFailureWant(t, s, `[1;2].get([0])`, "exactly two coordinates")
}
