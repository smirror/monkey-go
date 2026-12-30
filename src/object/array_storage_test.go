package object

import (
	"math"
	"monkey-go/src/types"
	"testing"
)

func TestExperimentalArrayPacking(t *testing.T) {
	a := NewArrayWithStorage(nil, PackedArrays)
	for i := range 130 {
		a = a.Push(&Integer{Value: int64(i)})
	}
	packed, ok := a.storage.(*typedStorage[int64])
	if !ok || !packed.values.chunked || a.Elements != nil {
		t.Fatal("expected packed chunks")
	}
	b, ok := a.With(-1, &Integer{Value: 999})
	if !ok || b.Len() != 130 {
		t.Fatal("update")
	}
	if old, _ := a.At(-1); old.Inspect() != "129" {
		t.Fatal("alias changed")
	}
	if updated, _ := b.At(-1); updated.Inspect() != "999" {
		t.Fatal("update missing")
	}
	mixed := a.Push(&String{Value: "mixed"})
	if _, ok := mixed.storage.(*typedStorage[Object]); !ok {
		t.Fatal("missing boxed fallback")
	}
	if v, _ := mixed.At(-1); v.Inspect() != "mixed" {
		t.Fatal(v)
	}
	copy := a.CopyElements()
	copy[0] = &Integer{Value: 1000}
	copy[1].(*Integer).Value = 1000
	if v, _ := a.At(1); v.Inspect() != "1" {
		t.Fatal("packed host snapshot changed")
	}
}

func TestExperimentalArrayNumericBitsAndClosures(t *testing.T) {
	for _, bits := range []uint32{0x80000000, 1, 0x7f7fffff} {
		a := NewArrayWithStorage([]Object{&Float32{Value: math.Float32frombits(bits)}}, PackedArrays)
		v, ok := a.At(0)
		if !ok || math.Float32bits(v.(*Float32).Value) != bits {
			t.Fatal(bits)
		}
	}
	for _, bits := range []uint64{0x8000000000000000, 1, 0x7fefffffffffffff} {
		a := NewArrayWithStorage([]Object{&Float{Value: math.Float64frombits(bits)}}, PackedArrays)
		v, ok := a.At(-1)
		if !ok || math.Float64bits(v.(*Float).Value) != bits {
			t.Fatal(bits)
		}
	}
	u8, _ := NewFixedInteger(types.U8, 255)
	a := NewArrayWithStorage([]Object{u8}, PackedArrays)
	v, ok := a.At(0)
	if !ok || v.Type() != "U8" || v.Inspect() != "255" {
		t.Fatal(v)
	}
	env := NewEnvironment()
	env.Set("n", &Integer{Value: 1})
	cell := &Function{Env: env.Capture()}
	for _, mode := range []ArrayStorageMode{ChunkedArrays, PackedArrays} {
		a := NewArrayWithStorage([]Object{cell, &Integer{Value: 2}}, mode)
		b := a.Push(cell)
		if _, ok := env.Reassign("n", &Integer{Value: 42}); !ok {
			t.Fatal("write")
		}
		for _, array := range []*Array{a, b} {
			v, _ := array.At(0)
			if v != cell {
				t.Fatal("identity lost")
			}
			if val, _ := v.(*Function).Env.Get("n"); val.Inspect() != "42" {
				t.Fatal(val)
			}
		}
	}
}
