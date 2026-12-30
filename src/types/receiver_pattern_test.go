package types

import "testing"

func TestNestedReceiverPatternMatching(t *testing.T) {
	v, w := FreshVariable(), FreshVariable()
	box, err := NewGenericStruct("Box", []*Type{v}, []Field{{Name: "value", Type: v}})
	if err != nil {
		t.Fatal(err)
	}
	wrap := func(k Kind, x *Type) *Type {
		inner, err := Apply(k, x)
		if err != nil {
			t.Fatal(err)
		}
		outer, err := box.Apply(inner)
		if err != nil {
			t.Fatal(err)
		}
		return outer
	}
	array := wrap(Array, v)
	option := wrap(Option, w)
	concrete := wrap(Array, I64)
	if ReceiverTemplatesOverlap(array, option) {
		t.Fatal("different constructors overlap")
	}
	if !ReceiverTemplatesOverlap(array, concrete) {
		t.Fatal("closed instance not covered")
	}
	if MethodReceiverKey(array) != MethodReceiverKey(wrap(Array, w)) {
		t.Fatal("binder spelling changed key")
	}
	if MethodReceiverKey(array) == MethodReceiverKey(option) {
		t.Fatal("different patterns have same key")
	}
	sub, ok := ReceiverArguments(array, concrete)
	if !ok || !Equal(sub[v.ID()], I64) {
		t.Fatal("nested substitution lost", sub)
	}
	if _, ok := ReceiverArguments(array, option); ok {
		t.Fatal("mismatched constructor accepted")
	}
	rigid, err := box.Apply(w)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ReceiverArguments(array, rigid); ok {
		t.Fatal("assumed constructor for a rigid variable")
	}
	if !ReceiverTemplatesOverlap(array, rigid) {
		t.Fatal("wildcard should overlap nested pattern")
	}
}
func TestRepeatedReceiverOverlap(t *testing.T) {
	x, y := FreshVariable(), FreshVariable()
	pair, err := NewGenericStruct("Pair", []*Type{x, y}, []Field{{Name: "a", Type: x}, {Name: "b", Type: y}})
	if err != nil {
		t.Fatal(err)
	}
	p := func(a, b *Type) *Type {
		v, err := pair.Apply(a, b)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	array, _ := Apply(Array, x)
	option, _ := Apply(Option, y)
	same := p(x, x)
	if MethodReceiverKey(same) != MethodReceiverKey(p(y, y)) || MethodReceiverKey(same) == MethodReceiverKey(p(x, y)) {
		t.Fatal("binder equality was lost")
	}
	for _, tc := range []struct {
		a, b *Type
		want bool
	}{
		{same, p(I64, Bool), false}, {same, p(I64, I64), true}, {same, p(x, array), false},
		{p(x, array), p(option, y), false}, {p(x, array), p(array, y), true},
		{same, p(x, y), true}, {p(x, array), p(x, array), true},
	} {
		if ReceiverTemplatesOverlap(tc.a, tc.b) != tc.want || ReceiverTemplatesOverlap(tc.b, tc.a) != tc.want {
			t.Fatal(tc)
		}
	}
	checkRepeatedMatches(t, same, p, x, y)
}

func checkRepeatedMatches(t *testing.T, same *Type, p func(*Type, *Type) *Type, x, y *Type) {
	t.Helper()
	for _, tc := range []struct {
		actual *Type
		want   bool
	}{{p(x, x), true}, {p(x, y), false}, {p(I64, Bool), false}, {p(Bool, Bool), true}} {
		if _, ok := ReceiverArguments(same, tc.actual); ok != tc.want {
			t.Fatal(tc)
		}
	}
}
