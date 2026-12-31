package typecheck_test

import "testing"

func TestContextualTensorWidening(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let t:Tensor<i64>=[1,2]; t", "Tensor<i64>"},
		{"let t:Tensor<i64>=[1,2;3,4]; t", "Tensor<i64>"},
		{"let t:Tensor<i64>=[]; t", "Tensor<i64>"},
		{"fn f(x:Tensor<i64>){x}; f([1,2])", "Tensor<i64>"},
		{"fn f(x:Tensor<i64,3>)->Tensor<i64>{x}; f", "fn(Tensor<i64,3>)->Tensor<i64>"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}
func TestTensorWideningInvariant(t *testing.T) {
	reject(t, "let a=[1,2]; let t:Tensor<f64>=a; t", "cannot assign")
	reject(t, "let t:Tensor<i64>=[1]; let a:Array<i64>=t; a", "cannot assign")
}

func TestAmbiguousTensorResultNeedsAnnotation(t *testing.T) {
	reject(t, `let r = ok([1]); let x: Result<Tensor<i64>, Bool> | Result<Tensor<i64>, String> = r`, "ambiguous Tensor widening")
	checkType(t, `let r = ok([1]); let x: Result<Tensor<i64>, String> = r; x`, "Result<Tensor<i64>,String>")
	reject(t, `let x = if true { [1] } else { [false;] }; let t: Tensor<i64> = x`, "cannot assign")
	reject(t, `let x = 1; let t: Tensor<i64> = x`, "cannot assign")
}
