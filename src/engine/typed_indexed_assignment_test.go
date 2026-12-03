package engine

import "testing"

func TestTypedIndexedAssignmentAcrossSubmissions(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let a=[[1,2]]; let mut b=a; b[0, -1]=42; b","[[1, 42]]")
	executeTypedWant(t,s,"a","[[1, 2]]")
	typedFailureWant(t,s,"b[0, 0]=\"bad\"","cannot assign String to i64")
	executeTypedWant(t,s,"b","[[1, 42]]")
	typedFailureWant(t,s,"b[0, 0]=40; b[0, 8]=7;","array update index out of range")
	executeTypedWant(t,s,"b","[[40, 42]]")
	executeTypedWant(t,s,"let mut h:HashMap[String,f64]={}; h[\"x\"]=42; h[\"x\"]","42.0")
}

func TestTypedMultidimensionalSubscripts(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut matrix = [[1, 2], [3, 4]]; matrix[1, -1]", "4")
	executeTypedWant(t, s, "matrix[0, 1] = 99; matrix[0, 1]", "99")
	executeTypedWant(t, s, "matrix[9, 0]", "None")
	executeTypedWant(t, s, "matrix[0, 9]", "None")
	executeTypedWant(t, s, "let tensor = [[[42]]]; tensor[0, 0, 0]", "42")
	typedFailureWant(t, s, "matrix[0, true]", "cannot assign Bool to i64")
	typedFailureWant(t, s, "matrix[0][1]", "comma-separated coordinates")
}
