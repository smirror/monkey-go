package object

import (
	"math"
	"testing"
)

func TestArrayAccessorsPreserveSnapshots(t *testing.T) {
	x := &Integer{Value: 1}
	y := &Integer{Value: 2}
	z := &Integer{Value: 3}
	backing := make([]Object, 2, 4)
	backing[0], backing[1] = x, y
	a := &Array{Elements: backing}
	if a.Len() != 2 {
		t.Fatal(a.Len())
	}
	for _, index := range []int64{-3, 2, math.MinInt64, math.MaxInt64} {
		if _, ok := a.At(index); ok {
			t.Fatal(index)
		}
		if got, ok := a.With(index, z); ok || got != a {
			t.Fatal(index)
		}
	}
	if got, ok := a.At(-1); !ok || got != y {
		t.Fatal(got, ok)
	}
	b, ok := a.With(-1, z)
	if !ok || b.Inspect() != "[1, 3]" || a.Inspect() != "[1, 2]" {
		t.Fatal(a, b)
	}
	c := a.Push(z)
	if c.Inspect() != "[1, 2, 3]" || a.Len() != 2 || backing[:3][2] != nil {
		t.Fatal(a, c)
	}
	snapshot := a.CopyElements()
	snapshot[0] = z
	tail := a.Tail()
	tail.Elements[0] = z
	if a.Inspect() != "[1, 2]" {
		t.Fatal(a)
	}
	if (&Array{}).Tail().Len() != 0 {
		t.Fatal("empty tail")
	}
}

func TestArrayAccessorsPreserveLegacyPayloadAndIdentity(t *testing.T) {
	child := &Array{}
	a := &Array{Elements: []Object{nil, child, &String{Value: "mixed"}}}
	if value, ok := a.At(0); !ok || value != nil {
		t.Fatal(value, ok)
	}
	if value, ok := a.At(1); !ok || value != child {
		t.Fatal(value, ok)
	}
	b := a.Push(&Integer{Value: 4})
	if value, ok := b.At(1); !ok || value != child {
		t.Fatal(value, ok)
	}
	it := a.Iterator()
	a.Elements = nil // legacy host replacement must not change the captured slice
	if value, ok := it.Next(); !ok || value != nil {
		t.Fatal(value, ok)
	}
	if value, ok := it.Next(); !ok || value != child {
		t.Fatal(value, ok)
	}
}
