package types

import "testing"

func TestMatrixDescriptorAndInvariantUnification(t *testing.T) {
	element := FreshVariable()
	abstract := applied(t, Matrix, element)
	concrete := applied(t, Matrix, I64)
	var solver Solver
	if err := solver.Unify(abstract, concrete); err != nil || !Equal(solver.Resolve(abstract), concrete) {
		t.Fatal("matrix inference failed", err)
	}
	if Assignable(concrete, applied(t, Matrix, joined(t, I64, Text))) {
		t.Fatal("matrix element type was widened implicitly")
	}
	if Assignable(concrete, applied(t, Array, applied(t, Array, I64))) {
		t.Fatal("matrix and nested array were conflated")
	}
}
