package typecheck

import (
	"testing"

	"monkey-go/src/types"
)

func TestDisplayFixedTensorDescriptor(t *testing.T) {
	element, err := types.FixedTensor(types.I64, 3)
	if err != nil {
		t.Fatal(err)
	}
	optional, err := types.Apply(types.Option, element)
	if err != nil {
		t.Fatal(err)
	}
	if got := Display(optional); got != "Option<Tensor<i64,3>>" {
		t.Fatalf("rank lost in nested display: %s", got)
	}
}
