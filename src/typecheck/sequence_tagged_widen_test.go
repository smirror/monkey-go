package typecheck_test

import "testing"

func TestTaggedSequenceWidenTypes(t *testing.T) {
	checkType(t, "let a=some([1,2]); let b:Option<Tensor<i64>>=a; b", "Option<Tensor<i64>>")
	checkType(t, "let a:Result<Matrix<i64>,String>=ok([42;]); let b:Result<Tensor<i64>,String>=a; b", "Result<Tensor<i64>,String>")
	checkType(t, "let x=if true {[1,2]}else{[1;2]}; let d:Tensor<i64>=x; d", "Tensor<i64>")
	reject(t, "let a=some([true]); let b:Option<Tensor<i64>>=a; b", "cannot assign")
	reject(t, "let a=[[1]]; let b:Array<Tensor<i64>>=a; b", "cannot assign")
}

func TestGenericSequenceWidenTypes(t *testing.T) {
	checkType(t, "fn f<T>(x:Tensor<T>){x}; f([1,2])", "Tensor<i64>")
	checkType(t, "fn f<T>(x:Option<Tensor<T>>){x}; let a=some([1,2]); f(a)", "Option<Tensor<i64>>")
}
