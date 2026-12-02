package builtin

import (
	"math"
	"monkey-go/src/object"
	"testing"
)

const legacyLookupError = "collection lookup found a legacy null or nil payload; store an explicit Option or non-null value"

func ints(values ...int64) *object.Array {
	elements := make([]object.Object, len(values))
	for i, value := range values {
		elements[i] = &object.Integer{Value: value}
	}
	return &object.Array{Elements: elements}
}

func intIndex(index int64) *object.Integer {
	return &object.Integer{Value: index}
}

func TestArrayLookupBounds(t *testing.T) {
	array := ints(10, 20, 30)
	for _, tc := range []struct {
		index int64
		want  string
	}{
		{0, "10"}, {1, "20"}, {2, "30"},
		{-1, "30"}, {-2, "20"}, {-3, "10"},
	} {
		assertSome(t, ArrayIndex(array, intIndex(tc.index)), object.INTEGER_OBJ, tc.want)
	}
	for _, index := range []int64{3, -4, math.MinInt64, math.MaxInt64} {
		assertNone(t, ArrayIndex(array, intIndex(index)))
	}
	for _, index := range []int64{0, -1, math.MinInt64} {
		assertNone(t, ArrayIndex(ints(), intIndex(index)))
	}
}

func TestArrayLookupRejectsWrongIndexType(t *testing.T) {
	for _, value := range []object.Object{
		&object.Float{}, &object.Boolean{}, &object.String{}, &object.Null{}, &object.Option{},
	} {
		assertError(t, ArrayIndex(ints(1), value), "array index must be INTEGER, got "+string(value.Type()))
	}
}

func hashWith(key object.Hashable, value object.Object) *object.HashMap {
	return &object.HashMap{Pairs: map[object.HashKey]object.HashPair{
		key.HashKey(): {Key: key.(object.Object), Value: value},
	}}
}

func TestHashLookupPresence(t *testing.T) {
	for _, key := range []object.Object{
		stringValue("a"), intIndex(-1), &object.Boolean{Value: false},
	} {
		hash := hashWith(key.(object.Hashable), intIndex(42))
		assertSome(t, HashIndex(hash, key), object.INTEGER_OBJ, "42")
		assertNone(t, HashIndex(&object.HashMap{}, key))
		assertNone(t, HashIndex(hash, stringValue("absent")))
	}
}

func TestHashLookupRejectsUnhashableKeys(t *testing.T) {
	for _, key := range []object.Object{
		&object.Float{}, &object.Array{}, &object.Option{}, &object.Null{},
	} {
		assertError(t, HashIndex(&object.HashMap{}, key), "unusable as hash key: "+string(key.Type()))
	}
}

func TestLookupPreservesNestedOption(t *testing.T) {
	absent := &object.Option{}
	array := &object.Array{Elements: []object.Object{absent}}
	hash := hashWith(stringValue("key"), absent)
	assertSome(t, ArrayIndex(array, intIndex(0)), object.OPTION_OBJ, "None")
	assertSome(t, First(array), object.OPTION_OBJ, "None")
	assertSome(t, Last(array), object.OPTION_OBJ, "None")
	assertSome(t, HashIndex(hash, stringValue("key")), object.OPTION_OBJ, "None")
	assertNone(t, HashIndex(hash, stringValue("missing")))
}

func TestLookupDistinguishesLegacyPayloadFromAbsence(t *testing.T) {
	for _, value := range []object.Object{nil, &object.Null{}} {
		array := &object.Array{Elements: []object.Object{value}}
		hash := hashWith(stringValue("key"), value)
		assertError(t, ArrayIndex(array, intIndex(0)), legacyLookupError)
		assertError(t, First(array), legacyLookupError)
		assertError(t, Last(array), legacyLookupError)
		assertError(t, HashIndex(hash, stringValue("key")), legacyLookupError)
		assertNone(t, ArrayIndex(array, intIndex(1)))
		assertNone(t, HashIndex(hash, stringValue("missing")))
	}
}

func FuzzArrayIndex(f *testing.F) {
	for _, index := range []int64{0, 1, -1, -3, -4, math.MinInt64, math.MaxInt64} {
		f.Add([]byte{1, 2, 3}, index)
	}
	f.Add([]byte{}, int64(-1))
	f.Fuzz(func(t *testing.T, values []byte, index int64) {
		if len(values) > 1024 {
			t.Skip()
		}
		array := &object.Array{Elements: make([]object.Object, len(values))}
		for i, value := range values {
			array.Elements[i] = intIndex(int64(value))
		}
		checkArrayIndexOracle(t, array, index)
	})
}

func checkArrayIndexOracle(t *testing.T, array *object.Array, index int64) {
	t.Helper()
	result := ArrayIndex(array, intIndex(index))
	// Compare against an independent enumeration of both valid index forms,
	// without adjusting or negating the supplied index.
	for i, value := range array.Elements {
		if index == int64(i) || index == int64(i)-int64(len(array.Elements)) {
			assertSome(t, result, object.INTEGER_OBJ, value.Inspect())
			return
		}
	}
	assertNone(t, result)
}
