package types

import "testing"

func TestQuantifiedRuntimeDescriptor(t *testing.T) {
	v := FreshVariable()
	poly := identityType(t, v, false)
	if _, err := Binary("==", poly, poly); err != nil {
		t.Fatal(err)
	}
	wide, _ := Numeric(Float, 16, false)
	fn, _ := Callable([]Parameter{{Type: v}}, wide)
	unsupported, _ := Quantify([]*Type{v}, fn)
	if _, err := Binary("==", unsupported, unsupported); err == nil {
		t.Fatal("unsupported numeric width hidden inside quantifier")
	}
}
