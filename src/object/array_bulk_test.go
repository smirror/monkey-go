package object

import (
	"fmt"
	"math"
	"monkey-go/src/types"
	"testing"
)

func bulkFixtures() []struct {
	name  string
	value func(int) Object
} {
	return []struct {
		name  string
		value func(int) Object
	}{
		{"i64", func(i int) Object {
			if i == 0 {
				return &Integer{Value: math.MinInt64}
			}
			return &Integer{Value: int64(i)}
		}},
		{"u8", func(i int) Object { v, _ := NewFixedInteger(types.U8, int64(i%256)); return v }},
		{"f32", func(i int) Object {
			if i == 0 {
				return &Float32{Value: math.Float32frombits(0x80000000)}
			}
			return &Float32{Value: math.Float32frombits(uint32(i))}
		}},
		{"f64", func(i int) Object {
			if i == 0 {
				return &Float{Value: math.Float64frombits(0x8000000000000000)}
			}
			return &Float{Value: math.Float64frombits(uint64(i))}
		}},
	}
}

func TestArrayBulkMaterialization(t *testing.T) {
	for _, fixture := range bulkFixtures() {
		for _, n := range []int{1, 16, 64, 65, 129, 4096} {
			t.Run(fmt.Sprintf("%s/%d", fixture.name, n), func(t *testing.T) {
				values := make([]Object, n)
				for i := range values {
					values[i] = fixture.value(i)
				}
				array := NewArrayWithStorage(values, PackedArrays)
				first, second := array.CopyElements(), array.CopyElements()
				if len(first) != n || len(second) != n {
					t.Fatal("length mismatch")
				}
				for i := range first {
					if first[i] == second[i] || first[i] == values[i] {
						t.Fatal("packed box reused")
					}
					if i > 0 && first[i] == first[i-1] {
						t.Fatal("duplicate box identity")
					}
					if !types.Equal(NumberDescriptor(first[i]), NumberDescriptor(values[i])) {
						t.Fatal("width changed")
					}
					equal, err := EqualValues(first[i], values[i])
					if err != nil || !equal {
						t.Fatalf("value mismatch %d: %v", i, err)
					}
					switch v := values[i].(type) {
					case *Float32:
						if math.Float32bits(first[i].(*Float32).Value) != math.Float32bits(v.Value) {
							t.Fatal("f32 bits")
						}
					case *Float:
						if math.Float64bits(first[i].(*Float).Value) != math.Float64bits(v.Value) {
							t.Fatal("f64 bits")
						}
					}
				}
				switch v := first[0].(type) {
				case *Integer:
					v.Value = 17
				case *Float32:
					v.Value = 17
				case *Float:
					v.Value = 17
				case *FixedInteger:
					*v = boxU8Value(17)
				}
				current, _ := array.At(0)
				equal, err := EqualValues(current, second[0])
				if err != nil || !equal {
					t.Fatal("host write changed another snapshot")
				}
				equal, err = EqualValues(current, values[0])
				if err != nil || !equal {
					t.Fatal("host write changed packed source")
				}
				if n > 1 {
					equal, err = EqualValues(first[1], second[1])
					if err != nil || !equal {
						t.Fatal("host write changed adjacent slab element")
					}
				}
				first[0] = &Integer{Value: 999}
				current, _ = array.At(0)
				equal, err = EqualValues(current, second[0])
				if err != nil || !equal {
					t.Fatal("slot write changed source")
				}
			})
		}
	}
}

func TestArrayBulkBoxedIdentity(t *testing.T) {
	env := NewEnvironment()
	env.Set("n", &Integer{Value: 1})
	cell := &Function{Env: env.Capture()}
	nested := &Array{Elements: []Object{cell}}
	values := make([]Object, 129)
	for i := range values {
		values[i] = nested
	}
	values[64] = cell
	for _, mode := range []ArrayStorageMode{BoxedArrays, ChunkedArrays, PackedArrays, AdaptiveArrays} {
		a := NewArrayWithStorage(values, mode)
		for range 3 {
			a, _ = a.With(64, cell)
		}
		copy := a.CopyElements()
		if copy[0] != nested || copy[64] != cell {
			t.Fatal("boxed or closure identity changed")
		}
		copy[0] = cell
		if v, _ := a.At(0); v != nested {
			t.Fatal("copy changed source slots")
		}
		if _, ok := env.Reassign("n", &Integer{Value: 42}); !ok {
			t.Fatal("captured binding write")
		}
		if v, _ := copy[64].(*Function).Env.Get("n"); v.Inspect() != "42" {
			t.Fatal("lost captured binding")
		}
	}
	if out := NewArrayWithStorage(nil, PackedArrays).CopyElements(); len(out) != 0 {
		t.Fatal("empty copy")
	}
}

// The control is the pre-change materialization algorithm. Both paths
// share the exact same constructed/promotion state, types and CPU.
func BenchmarkArrayHostCopyComparison(b *testing.B) {
	for _, fixture := range bulkFixtures() {
		for _, n := range []int{16, 256, 4096} {
			for _, mode := range []struct {
				name  string
				value ArrayStorageMode
			}{{"packed", PackedArrays}, {"chunked", ChunkedArrays}} {
				values := make([]Object, n)
				for i := range values {
					values[i] = fixture.value(i)
				}
				array := NewArrayWithStorage(values, mode.value)
				b.Run(fmt.Sprintf("%s/n%d/%s", fixture.name, n, mode.name), func(b *testing.B) {
					for _, strategy := range []struct {
						name string
						copy func(*Array) []Object
					}{
						{"per_index", func(a *Array) []Object {
							out := make([]Object, a.Len())
							for i := range out {
								out[i], _ = a.At(int64(i))
							}
							return out
						}},
						{"bulk", func(a *Array) []Object { return a.CopyElements() }},
					} {
						b.Run(strategy.name, func(b *testing.B) {
							b.ReportAllocs()
							var result []Object
							for b.Loop() {
								result = strategy.copy(array)
							}
							if len(result) != n {
								b.Fatal("length")
							}
							equal, err := EqualValues(result[n-1], values[n-1])
							if err != nil || !equal {
								b.Fatal("value mismatch")
							}
						})
					}
				})
			}
		}
	}
}
