package typecheck_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestTensorNarrowCheckedLowering(t *testing.T) {
	for _, source := range []string{
		"Tensor.narrow<Tensor<i64,3>>(Tensor.zeros<i64>([2,1,1]))",
		"Tensor.narrow<Tensor<i64,1>>(Tensor.zeros<i64>([2]))",
		"Tensor.narrow<Tensor<i64,2>>(Tensor.zeros<i64>([2,1]))",
		"Tensor.narrow<Tensor<i64,0>>(Tensor.zeros<i64>([]))",
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("narrow.mk", source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
	}
}
