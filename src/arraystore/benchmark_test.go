package arraystore_test

import (
	"fmt"
	"monkey-go/src/arraystore"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

type storage[T any, S any] interface {
	Len() int
	At(int64) (T, bool)
	Push(T) S
	With(int64, T) (S, bool)
	Copy() []T
}

func BenchmarkArrayStorage(b *testing.B) {
	for _, n := range []int{16, 256, 4096} {
		b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
			benchRepresentations(b, n, "boxed", func(i int) object.Object { return &object.Integer{Value: int64(i)} }, func(v object.Object) int64 { return v.(*object.Integer).Value }, func(v object.Object) object.Object { return v })
			benchRepresentations(b, n, "i64", func(i int) int64 { return int64(i) }, func(v int64) int64 { return v }, func(v int64) object.Object { return &object.Integer{Value: v} })
			benchRepresentations(b, n, "u8", func(i int) uint8 { return uint8(i % 128) }, func(v uint8) int64 { return int64(v) }, boxByte)
			benchRepresentations(b, n, "f32", func(i int) float32 { return float32(i) }, func(v float32) int64 { return int64(v) }, func(v float32) object.Object { return &object.Float32{Value: v} })
			benchRepresentations(b, n, "f64", func(i int) float64 { return float64(i) }, func(v float64) int64 { return int64(v) }, func(v float64) object.Object { return &object.Float{Value: v} })
		})
	}
}

func boxByte(v uint8) object.Object {
	value, _ := object.NewFixedInteger(types.U8, int64(v))
	return value
}

func benchRepresentations[T any](b *testing.B, n int, name string, makeValue func(int) T, number func(T) int64, box func(T) object.Object) {
	input := make([]T, n)
	var want int64
	for i := range input {
		input[i] = makeValue(i)
		want += number(input[i])
	}
	b.Run(name+"/flat", func(b *testing.B) {
		benchStorage(b, input, want, number, box, arraystore.NewFlat[T])
	})
	b.Run(name+"/chunked", func(b *testing.B) {
		benchStorage(b, input, want, number, box, arraystore.NewChunked[T])
	})
}

func benchStorage[T any, S storage[T, S]](b *testing.B, input []T, want int64, number func(T) int64, box func(T) object.Object, newStore func([]T) S) {
	base := newStore(input)
	b.Run("construct", func(b *testing.B) {
		b.ReportAllocs()
		var result S
		for b.Loop() {
			result = newStore(input)
		}
		if result.Len() != len(input) {
			b.Fatal("length mismatch")
		}
	})
	b.Run("append_all", func(b *testing.B) {
		b.ReportAllocs()
		var result S
		for b.Loop() {
			result = newStore(nil)
			for _, v := range input {
				result = result.Push(v)
			}
		}
		if checksum(result, number) != want {
			b.Fatal("append mismatch")
		}
	})
	b.Run("scan", func(b *testing.B) {
		b.ReportAllocs()
		var sum int64
		for b.Loop() {
			sum = checksum(base, number)
		}
		if sum != want {
			b.Fatal("scan mismatch")
		}
	})
	b.Run("update_snapshot", func(b *testing.B) {
		b.ReportAllocs()
		var result S
		position := int64(len(input) / 2)
		replacement := input[0]
		for b.Loop() {
			result, _ = base.With(position, replacement)
		}
		if checksum(result, number) != want-number(input[position])+number(replacement) || checksum(base, number) != want {
			b.Fatal("snapshot mismatch")
		}
	})
	b.Run("host_boxed_copy", func(b *testing.B) {
		b.ReportAllocs()
		var result []object.Object
		for b.Loop() {
			result = make([]object.Object, base.Len())
			for i := range result {
				value, _ := base.At(int64(i))
				result[i] = box(value)
			}
		}
		if len(result) != len(input) || result[len(result)-1].Inspect() != box(input[len(input)-1]).Inspect() {
			b.Fatal("host boundary mismatch")
		}
	})
}

func checksum[T any, S storage[T, S]](store S, number func(T) int64) int64 {
	var sum int64
	for i := 0; i < store.Len(); i++ {
		v, _ := store.At(int64(i))
		sum += number(v)
	}
	return sum
}
