package evaluator_test

import (
	"monkey-go/src/engine"
	"testing"
)

func TestNaturalFailedUpdatePreservesNestedField(t *testing.T) {
	s := engine.NewSession(engine.Options{Typed: true})
	setup := s.Execute("shape.mk", `struct Vec<const N>{data:Array<i64> shape(N)}
struct Box{v:Vec<0>}
let mut box=Box{v:Vec{data:[]}};`)
	if len(setup.Diagnostics) != 0 {
		t.Fatal(setup.Diagnostics)
	}
	failed := s.Execute("shape.mk", `box.v.data=[1]`)
	if len(failed.Diagnostics) != 1 || failed.Diagnostics[0].Message != "shape mismatch for Vec.data: got [1], want [0]" {
		t.Fatal(failed.Diagnostics)
	}
	out := s.Execute("shape.mk", `box.v.data`)
	if len(out.Diagnostics) != 0 || out.Value == nil {
		t.Fatal(out.Diagnostics)
	}
	if got := out.Value.Inspect(); got != "[]" {
		t.Fatal(got)
	}
}
