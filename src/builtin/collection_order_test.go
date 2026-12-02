package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestReverseReturnsFreshArray(t *testing.T) {
	array := ints(1, 2, 3)
	reversed := Reverse(array).(*object.Array)
	assertValue(t, reversed, object.ARRAY_OBJ, "[3, 2, 1]")
	reversed.Elements[0] = intIndex(99)
	assertValue(t, array, object.ARRAY_OBJ, "[1, 2, 3]")
	assertValue(t, Reverse(ints()), object.ARRAY_OBJ, "[]")
	assertValue(t, Reverse(ints(1)), object.ARRAY_OBJ, "[1]")
}

func TestHashProjectionsCanonicalOrder(t *testing.T) {
	hash := &object.HashMap{Pairs: make(map[object.HashKey]object.HashPair)}
	for i, key := range []object.Object{
		stringValue("b"), intIndex(2), &object.Boolean{Value: true},
		stringValue("a"), intIndex(-3), &object.Boolean{Value: false},
	} {
		hash.Pairs[key.(object.Hashable).HashKey()] = object.HashPair{Key: key, Value: intIndex(int64(i))}
	}
	for range 10 {
		assertValue(t, Keys(hash), object.ARRAY_OBJ, "[false, true, -3, 2, a, b]")
		assertValue(t, Values(hash), object.ARRAY_OBJ, "[5, 2, 4, 1, 3, 0]")
	}
}

func TestEmptyHashProjections(t *testing.T) {
	assertValue(t, Keys(&object.HashMap{}), object.ARRAY_OBJ, "[]")
	assertValue(t, Values(&object.HashMap{}), object.ARRAY_OBJ, "[]")
}

func TestCollectionOrderMisuse(t *testing.T) {
	assertError(t, Reverse(), "wrong number of arguments to `reverse`. got=0, want=1")
	assertError(t, Reverse(intIndex(1)), "argument to `reverse` must be ARRAY, got INTEGER")
	assertError(t, Keys(), "wrong number of arguments to `keys`. got=0, want=1")
	assertError(t, Keys(ints()), "argument to `keys` must be HASHMAP, got ARRAY")
	assertError(t, Values(), "wrong number of arguments to `values`. got=0, want=1")
	assertError(t, Values(ints()), "argument to `values` must be HASHMAP, got ARRAY")
}
