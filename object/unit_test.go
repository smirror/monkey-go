package object

import "testing"

func TestUnitValue(t *testing.T) {
	var value Object = &Unit{}
	if value.Type() != UNIT_OBJ || value.Inspect() != "()" {
		t.Fatalf("unexpected Unit: %s", value.Inspect())
	}
	if _, ok := value.(Hashable); ok {
		t.Fatal("Unit must not be hashable")
	}
	option, valid := NewSome(value)
	if !valid || option.Inspect() != "Some(())" {
		t.Fatal("Unit is an ordinary present value")
	}
	result, valid := NewResult(value, true)
	if !valid || result.Inspect() != "Ok(())" {
		t.Fatal("Unit is an ordinary success payload")
	}
}
