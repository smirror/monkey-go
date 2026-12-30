package engine

import "testing"

func TestTaggedTensorWidening(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let a=some([1,2]); let b:Option<Tensor<i64>>=a; match b{Some(x)=>x.get([1]),None=>none()}`, "Some(2)")
	executeTypedWant(t, s, `let r:Result<Matrix<i64>,String>=ok([42;]); let d:Result<Tensor<i64>,String>=r; match d{Ok(x)=>x.rank(),Err(_)=>-1}`, "2")
	executeTypedWant(t, s, `let bad:Result<Matrix<i64>,String>=err("bad"); let d:Result<Tensor<i64>,String>=bad; d`, "Err(bad)")
	executeTypedWant(t, s, `let a:Option<Array<i64>>=none(); let b:Option<Tensor<i64>>=a; b`, "None")
}

func TestUnionTensorWidening(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let x=if true {[1,2]}else{[1;2]}; let d:Tensor<i64>=x; d.shape()`, "[2]")
	typedFailureWant(t, s, `let x=if true {[1,2]}else{[true;]}; let d:Tensor<i64>=x; d`, "cannot assign")
}

func TestTensorUnionSelection(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let a = [1,2]; let r = ok(a); a.len()`, "2")
	for _, target := range []string{
		"Result<Tensor<i64>,String> | Result<Tensor<i64>,Bool>",
		"Result<Tensor<i64>,Bool> | Result<Tensor<i64>,String>",
	} {
		typedFailureWant(t, s, "let ambiguous: "+target+" = r", "ambiguous Tensor widening")
	}
	typedFailureWant(t, s, `let wrong: Tensor<f64> | Bool = a`, "cannot assign")
	typedFailureWant(t, s, `let wide: Tensor<i64 | Bool> | String = a`, "cannot assign")
	executeTypedWant(t, s, `let exact: Array<i64> | Tensor<i64> = a; type(exact)`, "ARRAY")
	executeTypedWant(t, s, `let unique: Tensor<i64> | Tensor<f64> = a; type(unique)`, "TENSOR")
}
