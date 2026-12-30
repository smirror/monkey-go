package typecheck_test

import "testing"

func TestMatrixMapInference(t *testing.T) {
	checkType(t, `[1,2;3,4].map(fn(x){x*2})`, "Matrix<i64>")
	checkType(t, `[1;2].map(fn(x){string(x)})`, "Matrix<String>")
	checkType(t, `[1;2].map(fn(x){some(x)})`, "Matrix<Option<i64>>")
	checkType(t, `let m:Matrix<f64>=[1;2].map(fn(x){2.5});m`, "Matrix<f64>")
	reject(t, `[1;2].filter(fn(x){true})`, "requires Array")
	reject(t, `[1;2].map(fn(x:String){x})`, "cannot assign")
}
