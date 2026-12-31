package object

import (
	"monkey-go/src/types"
	"testing"
)

func definedBaseFixture(t *testing.T, base *types.Type) *types.Type {
	t.Helper()
	d, err := types.NewDefined("Wrapped", base)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestDefinedArrayPayload(t *testing.T) {
	base, _ := types.Apply(types.Array, types.I64)
	layout := definedBaseFixture(t, base)
	raw := &Array{Elements: []Object{&Integer{Value: 1}}}
	v, ok := NewDefinedValue(layout, raw)
	if !ok || v.BaseValue() != raw {
		t.Fatal("array copied or rejected")
	}
	if _, ok := v.(Hashable); ok {
		t.Fatal("aggregate key")
	}
	if _, ok := NewDefinedValue(layout, &String{}); ok {
		t.Fatal("wrong representation")
	}
	copy, _ := raw.With(0, &Integer{Value: 42})
	if v.BaseValue().Inspect() != "[1]" || copy.Inspect() != "[42]" {
		t.Fatal("snapshot lost")
	}
}
func TestDefinedNominalPayload(t *testing.T) {
	a, _ := types.NewStruct("P", nil)
	b, _ := types.NewStruct("P", nil)
	layout := definedBaseFixture(t, a)
	record, _ := NewRecord(a, nil)
	if _, ok := NewDefinedValue(layout, record); !ok {
		t.Fatal("record rejected")
	}
	other, _ := NewRecord(b, nil)
	if _, ok := NewDefinedValue(layout, other); ok {
		t.Fatal("wrong nominal layout accepted")
	}
}
func TestDefinedUnionPayload(t *testing.T) {
	base, _ := types.Join(types.I64, types.Text, types.NoneType)
	layout := definedBaseFixture(t, base)
	for _, value := range []Object{&Integer{Value: 1}, &String{Value: "a"}, &Option{}} {
		wrapped, ok := NewDefinedValue(layout, value)
		if !ok {
			t.Fatal("valid union alternative rejected")
		}
		if _, ok := wrapped.(Hashable); ok {
			t.Fatal("payload-dependent hashability")
		}
	}
	if _, ok := NewDefinedValue(layout, &Boolean{}); ok {
		t.Fatal("wrong union alternative")
	}
}
func TestDefinedCallablePayload(t *testing.T) {
	sig, _ := types.Callable([]types.Parameter{{Type: types.I64}}, types.I64)
	other, _ := types.Callable([]types.Parameter{{Type: types.I64, ByName: true}}, types.I64)
	layout := definedBaseFixture(t, sig)
	fn := &Function{Signature: sig}
	v, ok := NewDefinedValue(layout, fn)
	if !ok || v.BaseValue() != fn {
		t.Fatal("function identity")
	}
	if _, ok := NewDefinedValue(layout, &Function{Signature: other}); ok {
		t.Fatal("lazy signature erased")
	}
	if _, ok := NewDefinedValue(layout, &Builtin{Fn: func(...Object) Object { return &Integer{} }}); !ok {
		t.Fatal("checked builtin rejected")
	}
}
func TestDefinedTuplePayload(t *testing.T) {
	tuple, _ := types.Apply(types.Tuple, types.I64)
	layout := definedBaseFixture(t, tuple)
	if _, ok := NewDefinedValue(layout, &Tuple{}); ok {
		t.Fatal("wrong tuple arity")
	}
	if _, ok := NewDefinedValue(layout, &Tuple{Elements: []Object{&Integer{}}}); !ok {
		t.Fatal("tuple rejected")
	}
}
