package engine

import "testing"

func TestTypedIndexedAssignmentAcrossSubmissions(t *testing.T){
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let a=[[1,2]]; let mut b=a; b[0][-1]=42; b","[[1, 42]]")
	executeTypedWant(t,s,"a","[[1, 2]]")
	typedFailureWant(t,s,"b[0][0]=\"bad\"","cannot assign String to i64")
	executeTypedWant(t,s,"b","[[1, 42]]")
	typedFailureWant(t,s,"b[0][0]=40; b[0][8]=7;","array update index out of range")
	executeTypedWant(t,s,"b","[[40, 42]]")
	executeTypedWant(t,s,"let mut h:HashMap[String,f64]={}; h[\"x\"]=42; h[\"x\"]","42.0")
}
