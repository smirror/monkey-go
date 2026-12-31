package evaluator_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestRuntimeSequenceWidening(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let a=[1,2]; let d:Tensor<i64>=a; d", "Tensor(shape=[2], values=[1, 2])"},
		{"let a=[1;2]; let d:Tensor<i64>=a; d", "Tensor(shape=[2 1], values=[1, 2])"},
		{"let a=some([42]); let d:Option<Tensor<i64>>=a; d", "Some(Tensor(shape=[1], values=[42]))"},
		{"let a:Option<Array<i64>>=none(); let d:Option<Tensor<i64>>=a; d", "None"},
		{"let a:Result<Matrix<i64>,String>=ok([42;]); let d:Result<Tensor<i64>,String>=a; d", "Ok(Tensor(shape=[1 1], values=[42]))"},
		{"let a:Result<Matrix<i64>,String>=err(\"bad\"); let d:Result<Tensor<i64>,String>=a; d", "Err(bad)"},
		{"let a:Result<String,Array<i64>>=err([42]); let d:Result<String,Tensor<i64>>=a; d", "Err(Tensor(shape=[1], values=[42]))"},
		{"let a=if false {[1,2]}else{[1;2]}; let d:Tensor<i64>=a; d", "Tensor(shape=[2 1], values=[1, 2])"},
		{"fn f<T>(x:Tensor<T>){x}; f([42])", "Tensor(shape=[1], values=[42])"},
		{"let a=[42]; let x:Tensor<i64> | String=a; x", "Tensor(shape=[1], values=[42])"},
		{"let a=some([42]); let x:Option<Tensor<i64>> | String=a; x", "Some(Tensor(shape=[1], values=[42]))"},
		{"fn f(x:Tensor<i64> | String){x}; f([42])", "Tensor(shape=[1], values=[42])"},
		{"let a=[42]; let x:Array<i64> | Tensor<i64>=a; x", "[42]"},
		{"let a=if false {[42]}else{[42;]}; let x:Tensor<i64> | String=a; x", "Tensor(shape=[1 1], values=[42])"},
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("widen.mk", tc.source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
		if got := r.Value.Inspect(); got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.source, got, tc.want)
		}
	}
}
