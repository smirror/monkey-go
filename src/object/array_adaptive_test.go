package object

import (
	"math"
	"monkey-go/src/types"
	"testing"
)

func TestAdaptiveArrayPromotionAndSnapshot(t *testing.T) {
	values := make([]Object, adaptiveMinLength)
	for i := range values {
		values[i] = &Integer{Value: int64(i)}
	}
	base := NewArrayWithStorage(values, AdaptiveArrays)
	if base.storage != nil || base.edits != 0 {
		t.Fatal("read-only literal promoted")
	}
	first, _ := base.With(-1, &Integer{Value: 1000})
	second, _ := first.With(-1, &Integer{Value: 1001})
	if first.storage != nil || second.storage != nil {
		t.Fatal("premature promotion")
	}
	third, _ := second.With(-1, &Integer{Value: 1002})
	if packed, ok := third.storage.(*typedStorage[int64]); !ok || !packed.values.chunked {
		t.Fatal("missing primitive chunk promotion")
	}
	for _, tc := range []struct {
		a    *Array
		want string
	}{{base, "127"}, {first, "1000"}, {second, "1001"}, {third, "1002"}} {
		v, ok := tc.a.At(-1)
		if !ok || v.Inspect() != tc.want {
			t.Fatalf("snapshot: %v", v)
		}
	}
	if base.edits != 0 || first.edits != 1 || second.edits != 2 {
		t.Fatal("shared edit counter")
	}
	if _, ok := third.At(-int64(third.Len()) - 1); ok {
		t.Fatal("invalid negative index accepted")
	}
	mixed := third.Push(&String{Value: "text"})
	if _, ok := mixed.storage.(*typedStorage[Object]); !ok {
		t.Fatal("missing mixed fallback")
	}
	if v, _ := mixed.At(-1); v.Inspect() != "text" {
		t.Fatal(v)
	}
}

func TestAdaptiveSmallAndAppendThreshold(t *testing.T) {
	a := NewArrayWithStorage([]Object{&Integer{Value: 1}}, AdaptiveArrays)
	for i := range 20 {
		a, _ = a.With(0, &Integer{Value: int64(i)})
	}
	if a.storage != nil || a.edits != adaptiveMinEdits {
		t.Fatal("small array should remain boxed")
	}
	a = a.Tail()
	if a.mode != AdaptiveArrays || a.edits != 0 || a.Len() != 0 {
		t.Fatal("bulk rebuild policy")
	}
	for i := range adaptiveMinLength - 1 {
		a = a.Push(&Integer{Value: int64(i)})
	}
	if a.storage != nil {
		t.Fatal("premature append promotion")
	}
	old := a
	a = a.Push(&Integer{Value: 42})
	if _, ok := a.storage.(*typedStorage[int64]); !ok {
		t.Fatal("append did not promote")
	}
	if old.Len() != adaptiveMinLength-1 || a.Len() != adaptiveMinLength {
		t.Fatal("append changed old snapshot")
	}
}

func TestAdaptiveNumericAndClosureBoundary(t *testing.T) {
	cell := &Function{Env: NewEnvironment()}
	values := make([]Object, adaptiveMinLength)
	for i := range values {
		values[i] = cell
	}
	a := NewArrayWithStorage(values, AdaptiveArrays)
	for range adaptiveMinEdits {
		a, _ = a.With(0, cell)
	}
	if _, ok := a.storage.(*typedStorage[Object]); !ok {
		t.Fatal("closure payload must be boxed")
	}
	v, _ := a.At(-1)
	if v != cell {
		t.Fatal("closure identity lost")
	}
	clone := a.CopyElements()
	clone[0] = &Integer{Value: 7}
	v, _ = a.At(0)
	if v != cell {
		t.Fatal("host slice changed array")
	}
	for i := range values {
		values[i] = &Float32{Value: math.Float32frombits(0x80000000)}
	}
	f := NewArrayWithStorage(values, AdaptiveArrays)
	for range adaptiveMinEdits {
		f, _ = f.With(0, values[0])
	}
	v, _ = f.At(-1)
	if math.Float32bits(v.(*Float32).Value) != 0x80000000 {
		t.Fatal("signed zero")
	}
	u, _ := NewFixedInteger(types.U8, 255)
	for i := range values {
		values[i] = u
	}
	a = NewArrayWithStorage(values, AdaptiveArrays)
	for range adaptiveMinEdits {
		a, _ = a.With(0, u)
	}
	v, _ = a.At(0)
	if v.Type() != "U8" || v.Inspect() != "255" {
		t.Fatal("width lost")
	}
}
