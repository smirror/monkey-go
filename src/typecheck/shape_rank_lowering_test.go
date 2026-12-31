package typecheck_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestShapeRankCheckedLowering(t *testing.T) {
	for _, source := range []string{
		"Tensor.zeros<i64>([2,3,4])",
		"let shape=[2,3]; Tensor.zeros<i64>(shape)",
		"[1,2].reshape([2,1])",
		"[1,2].broadcastTo([2,2])",
		"let s=[2,2]; [1,2].broadcastTo(s)",
	} {
		r := engine.NewSession(engine.Options{Typed: true}).Execute("shape.mk", source)
		if len(r.Diagnostics) != 0 {
			t.Fatal(r.Diagnostics)
		}
	}
	reject(t, "true.reshape([1])", "requires Array, Matrix or Tensor")
}
