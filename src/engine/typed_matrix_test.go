package engine

import "testing"

func TestTypedRectangularMatrix(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let a=[[1,2],[3]]; type(a)", "ARRAY")
	executeTypedWant(t, s, "let mut m:Matrix[f64]=[1,2;3,4]; type(m)", "MATRIX")
	executeTypedWant(t, s, "let copy=m; m[0,-1]=42; m", "[1.0, 42.0; 3.0, 4.0]")
	executeTypedWant(t, s, "copy", "[1.0, 2.0; 3.0, 4.0]")
	executeTypedWant(t, s, "shape(m)", "(2, 2)")
	executeTypedWant(t, s, "m[-1,-1]", "4.0")
	executeTypedWant(t, s, "m[3,0]", "None")
	executeTypedWant(t, s, "m[0,3]", "None")
	typedFailureWant(t, s, "m[0,0]=true", "cannot assign Bool to f64")
	typedFailureWant(t, s, "m[0,3]=7", "matrix update index out of range")
	executeTypedWant(t, s, "m", "[1.0, 42.0; 3.0, 4.0]")
	executeTypedWant(t, s, "to_array(copy)", "[[1.0, 2.0], [3.0, 4.0]]")
	executeTypedWant(t, s, "to_matrix([[1,2],[3,4]])", "Ok([1, 2; 3, 4])")
	executeTypedWant(t, s, "to_matrix(a)", "Err(matrix requires nonempty rectangular rows)")
	executeTypedWant(t, s, "get([none();],0,0)", "Some(None)")
	executeTypedWant(t, s, "get([none();],0,1)", "None")
}

func TestMatrixEvaluationAndUpdateOrder(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut n=0; let mut m=[n+=1,n+=1;n+=1,n+=1]; (m,n)", "([1, 2; 3, 4], 4)")
	executeTypedWant(t, s, "let idx=fn()->i64{n+=1;0}; m[idx(),idx()]=42; n", "6")
	executeTypedWant(t, s, "m[8,idx()]", "None")
	executeTypedWant(t, s, "n", "6")
	typedFailureWant(t, s, "m[8,idx()]=(n+=1)", "matrix update index out of range")
	executeTypedWant(t, s, "n", "6")
	executeTypedWant(t, s, "let change=fn(x:Option[i64])->Option[i64]{m[0,0]=x?;some(1)}; change(none())", "None")
	executeTypedWant(t, s, "m", "[42, 2; 3, 4]")
	executeTypedWant(t, s, "let mut nested=[m]; nested[0,1,1]=99; nested[0,1,1]", "99")
	executeTypedWant(t, s, "m[1,1]", "4")
	executeTypedWant(t, s, "let cell=ref(1); let refs=[cell;cell]; write_ref(unwrap_or(get(refs,0,0),cell),42); read_ref(cell)", "42")
	executeTypedWant(t, s, "let make=macro(x){[x;x]}; make(7)", "[7; 7]")
}
