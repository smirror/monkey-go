package arraystore_test

import (
	"math"
	"monkey-go/src/arraystore"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestMixedAndNestedValuesPreserveClosureIdentity(t *testing.T) {
	env := object.NewEnvironment()
	env.Set("n", &object.Integer{Value: 1})
	cell := &object.Function{Env: env.Capture()}
	inner := &object.Array{Elements: []object.Object{&object.Integer{Value: 2}, cell}}
	mixed := []object.Object{inner, &object.String{Value: "text"}, cell}
	base := arraystore.NewChunked(mixed)
	flat := arraystore.NewFlat(mixed)
	changedInner := &object.Array{Elements: []object.Object{&object.Integer{Value: 42}, cell}}
	changed, ok := base.With(0, changedInner)
	if !ok {
		t.Fatal("update")
	}
	mixed[0] = &object.Integer{Value: 7}
	if v, _ := base.At(0); v != inner {
		t.Fatal("constructor retained slice")
	}
	if v, _ := flat.At(0); v != inner {
		t.Fatal("flat retained slice")
	}
	if v, _ := changed.At(0); v != changedInner {
		t.Fatal("update lost value")
	}
	if _, ok := env.Reassign("n", &object.Integer{Value: 9}); !ok {
		t.Fatal("captured binding mutation")
	}
	for _, snapshot := range []arraystore.Chunked[object.Object]{base, changed} {
		ref, ok := snapshot.At(-1)
		if !ok || ref != cell {
			t.Fatal("closure identity lost")
		}
		value, _ := ref.(*object.Function).Env.Get("n")
		if value.Inspect() != "9" {
			t.Fatal("shared write invisible")
		}
	}
}

func TestPackedNumericBoundaryBits(t *testing.T) {
	bytes := arraystore.NewChunked([]uint8{0, 255})
	v, ok := bytes.At(-1)
	box, valid := object.NewFixedInteger(types.U8, int64(v))
	if !ok || !valid || box.Inspect() != "255" || box.Type() != "U8" {
		t.Fatal("u8 changed")
	}
	ints := arraystore.NewFlat([]int64{math.MinInt64, math.MaxInt64})
	if v, _ := ints.At(0); v != math.MinInt64 {
		t.Fatal("i64 truncated")
	}
	for _, bits := range []uint32{0x80000000, 1, 0x7f7fffff} {
		x := math.Float32frombits(bits)
		v, _ := arraystore.NewChunked([]float32{x}).At(0)
		if math.Float32bits(v) != bits {
			t.Fatal("f32 bits changed")
		}
	}
	for _, bits := range []uint64{0x8000000000000000, 1, 0x7fefffffffffffff} {
		x := math.Float64frombits(bits)
		v, _ := arraystore.NewFlat([]float64{x}).At(0)
		if math.Float64bits(v) != bits {
			t.Fatal("f64 bits changed")
		}
	}
}
