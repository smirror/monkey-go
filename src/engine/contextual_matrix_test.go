package engine

import "testing"

func TestContextualMatrixLiteral(t *testing.T) {
	s := NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let a=[[1,2],[3,4]]; type(a)","ARRAY")
	executeTypedWant(t,s,"let mut m:Matrix[f64]=[[1,2],[3,4]]; (type(m),m.shape(),m[1,1])","(MATRIX, (2, 2), 4.0)")
	executeTypedWant(t,s,"let copy=m; m=[[5,6],[7,8]]; (copy[0,0],m[1,1])","(1.0, 8.0)")
	executeTypedWant(t,s,"fn get(m:Matrix[i64])->i64{m.get(1,0).unwrapOr(0)}; get([[1,2],[3,4]])","3")
	executeTypedWant(t,s,"fn make()->Matrix[i64]{[[1,2]]}; make().shape()","(1, 2)")
	executeTypedWant(t,s,"const GRID:Matrix[i64]=[[6*7]]; GRID[0,0]","42")
	executeTypedWant(t,s,"let mut n=0; let grid:Matrix[i64]=[[n+=1,n+=1],[n+=1,n+=1]]; (grid[0,1],grid[1,1],n)","(2, 4, 4)")
	typedFailureWant(t,s,"let bad:Matrix[i64]=[[1,2],[3]]","nonempty rectangular literal rows")
	typedFailureWant(t,s,"let bad:Matrix[i64]=[]","nonempty rectangular literal rows")
	typedFailureWant(t,s,"let row=[1,2]; let bad:Matrix[i64]=[row]","nonempty rectangular literal rows")
}
