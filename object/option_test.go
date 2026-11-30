package object

import "testing"

func TestOptionZeroValue(t *testing.T) {
	option := &Option{}
	if option.Type() != OPTION_OBJ {
		t.Fatalf("type = %s", option.Type())
	}
	value, present := option.Get()
	if present || value != nil {
		t.Fatalf("unexpected present payload: %v", value)
	}
	if option.Inspect() != "None" {
		t.Fatalf("unexpected display: %s", option.Inspect())
	}
	if _, ok := any(option).(Hashable); ok {
		t.Fatal("Option must not be hashable")
	}
}

func TestSomeRetainsValue(t *testing.T) {
	payload := &Integer{Value: 42}
	option, ok := NewSome(payload)
	if !ok {
		t.Fatal("valid payload was rejected")
	}
	got, present := option.Get()
	if !present || got != payload {
		t.Fatalf("unexpected payload: %v", got)
	}
	if option.Inspect() != "Some(42)" {
		t.Fatalf("unexpected display: %s", option.Inspect())
	}
}

func TestSomeRejectsNullPayload(t *testing.T) {
	for _, value := range []Object{nil, &Null{}} {
		if _, ok := NewSome(value); ok {
			t.Fatalf("accepted invalid payload: %v", value)
		}
	}
}
