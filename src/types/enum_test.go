package types

import "testing"

func TestNominalEnumDescriptors(t *testing.T) {
	variants := []Variant{{Name: "Idle"}, {Name: "Move", Payload: []*Type{I64, I64}}}
	e, err := NewEnum("Event", variants)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewEnum("Event", variants)
	if err != nil || Equal(e, other) || Assignable(e, other) || !Concrete(e) {
		t.Fatal("nominal enum identity failed")
	}
	variants[1].Payload[0] = Text
	index, payload, ok := e.VariantIndex("Move")
	if !ok || index != 1 || !Equal(payload[0], I64) {
		t.Fatal("enum descriptor aliases input")
	}
	payload[0] = Text
	copy := e.Variants()
	copy[1].Payload[0] = Text
	_, payload, _ = e.VariantIndex("Move")
	if !Equal(payload[0], I64) || e.EnumName() != "Event" {
		t.Fatal("variant payload leaked")
	}
	for _, bad := range [][]Variant{nil, {{Name: ""}}, {{Name: "A"}, {Name: "A"}}, {{Name: "A", Payload: []*Type{nil}}}, {{Name: "A", Payload: []*Type{FreshVariable()}}}} {
		if _, err := NewEnum("Bad", bad); err == nil {
			t.Fatal("invalid enum descriptor accepted")
		}
	}
}
