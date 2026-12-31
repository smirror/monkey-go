package engine

import "testing"

func TestFlattenSequence(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `let m=[1,2;3,4]; m.transpose().flatten()`, "[1, 3, 2, 4]")
		executeTypedWant(t, s, `m.toArray()`, "[[1, 2], [3, 4]]")
		executeTypedWant(t, s, `let mut a=m.flatten(); a[0]=99; (m,a)`, "([1, 2; 3, 4], [99, 2, 3, 4])")
		executeTypedWant(t, s, `[[1,2],[3]].flatten()`, "[[1, 2], [3]]")
	}
}
