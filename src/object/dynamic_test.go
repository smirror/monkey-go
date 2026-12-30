package object

import (
	"monkey-go/src/types"
	"testing"
)

func TestDynamicIntrinsicLayout(t *testing.T) {
	sig, _ := types.Callable(nil, types.I64)
	contract, _ := types.NewInterface("Sized", []types.Requirement{{Name: "len", Signature: sig}})
	text := &String{Value: "雪"}
	value, ok := PackDynamicValue(contract, types.Text, text)
	if !ok || value.Value() != text {
		t.Fatal("lost original value")
	}
	if _, ok := PackDynamicValue(contract, types.Text, &Integer{}); ok {
		t.Fatal("wrong representation")
	}
	if _, ok := PackDynamicValue(contract, types.IntRange, &Range{}); ok {
		t.Fatal("wrong contract")
	}
}

func checkDynamicPair(t *testing.T, a *DynamicValue) {
	t.Helper()
	first := a.Contract()
	signature, _ := first.Method("read")
	writer, _ := types.NewInterface("Writer", []types.Requirement{{Name: "write", Signature: signature}})
	both, _ := types.IntersectDynamicInterfaces(first, writer)
	pair, _ := NewDynamicValue(both, a.Value())
	if pair.Inspect() != "dyn (Reader + Writer)(Number {value: 42})" {
		t.Fatal(pair.Inspect())
	}
	if equal, err := EqualValues(pair, a); equal || err != nil {
		t.Fatal("wider contract compared equal")
	}
	if equal, err := EqualValues(a, pair); equal || err != nil {
		t.Fatal("narrower contract compared equal")
	}
}

func TestDynamicValueNominalEquality(t *testing.T) {
	signature, _ := types.Callable(nil, types.I64)
	first, _ := types.NewInterface("Reader", []types.Requirement{{Name: "read", Signature: signature}})
	second, _ := types.NewInterface("Reader", []types.Requirement{{Name: "read", Signature: signature}})
	layout, _ := types.NewStruct("Number", []types.Field{{Name: "value", Type: types.I64}})
	record, _ := NewRecord(layout, []Object{&Integer{42}})
	a, _ := NewDynamicValue(first, record)
	b, _ := NewDynamicValue(first, record)
	other, _ := NewDynamicValue(second, record)
	checkDynamicPair(t, a)
	if equal, err := EqualValues(a, b); !equal || err != nil {
		t.Fatal("equal nominal packages differ")
	}
	if equal, err := EqualValues(a, other); equal || err != nil {
		t.Fatal("contract identity erased")
	}
	if got, ok := NewDynamicValue(first, a); !ok || got != a {
		t.Fatal("same contract double packed")
	}
	if _, ok := NewDynamicValue(second, a); ok {
		t.Fatal("unrelated contract accepted")
	}
}
