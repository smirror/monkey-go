package typecheck_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestDenseRankCheckedLowering(t *testing.T) {
	for _, source := range []string{
		"[1,2].sum(0)",
		"[1,2;3,4].min(1)",
		"[1,2].add([3,4])",
		"let d:Tensor<i64>=[1,2;3,4]; d.add([1,2;3,4])",
		"[1,2;3,4].matmul([1;2])",
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("numeric.mk", source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
	}
	reject(t, "[1,2].add(1)", "numeric sequences")
	checkType(t, "[1,2;].matmul([1,2])", "Result<Array<i64>,String>")
}
