package builtin

import (
	"math/big"
	"monkey-go/src/object"
	"monkey-go/src/types"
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

func TestHashProjectionsWideIntegerOrder(t *testing.T) {
	// Include identical low words on distinct positive/negative values,
	// signed boundaries and a u64 that cannot fit into int64.
	specs := []struct {
		typ    *types.Type
		number string
	}{
		{types.I128, "-170141183460469231731687303715884105728"},
		{types.I128, "-18446744073709551616"},
		{types.I128, "-9223372036854775809"},
		{types.I64, "-9223372036854775808"},
		{types.I64, "0"},
		{types.I64, "9223372036854775807"},
		{types.U64, "9223372036854775808"},
		{types.U64, "18446744073709551615"},
		{types.U128, "18446744073709551616"},
		{types.U128, "36893488147419103232"},
		{types.U128, "340282366920938463463374607431768211455"},
	}
	hash := &object.HashMap{Pairs: make(map[object.HashKey]object.HashPair)}
	wantKeys := make([]object.Object, len(specs))
	wantValues := make([]object.Object, len(specs))
	for i, spec := range specs {
		n, ok := new(big.Int).SetString(spec.number, 10)
		if !ok {
			t.Fatal(spec.number)
		}
		var key object.Object
		if types.Equal(spec.typ, types.I64) {
			key = &object.Integer{Value: n.Int64()}
		} else {
			fixed, valid := object.NewFixedIntegerBig(spec.typ, n)
			if !valid {
				t.Fatalf("invalid %s fixture %s", spec.typ, spec.number)
			}
			key = fixed
		}
		value := intIndex(int64(i))
		wantKeys[i], wantValues[i] = key, value
		hash.Pairs[key.(object.Hashable).HashKey()] = object.HashPair{Key: key, Value: value}
	}
	if len(hash.Pairs) != len(specs) {
		t.Fatal("fixture key collision")
	}
	// Assert every pair in the strict numeric order deterministically;
	// this catches the original bug independently of randomized map order.
	for i, key := range wantKeys {
		for j, other := range wantKeys {
			got := compareHashKeys(hash, key.(object.Hashable).HashKey(), other.(object.Hashable).HashKey())
			if (i < j && got >= 0) || (i > j && got <= 0) || (i == j && got != 0) {
				t.Fatalf("compare(%s, %s) = %d", key.Inspect(), other.Inspect(), got)
			}
		}
	}
	for range 20 {
		assertValue(t, Keys(hash), object.ARRAY_OBJ, (&object.Array{Elements: wantKeys}).Inspect())
		assertValue(t, Values(hash), object.ARRAY_OBJ, (&object.Array{Elements: wantValues}).Inspect())
	}
}

func TestEntriesMixedAndNominalKeys(t *testing.T) {
	first, _ := types.NewDefined("Id", types.I64)
	second, _ := types.NewDefined("Id", types.I64)
	a, _ := object.NewDefinedValue(first, intIndex(1))
	b, _ := object.NewDefinedValue(second, intIndex(1))
	wide, _ := object.NewFixedIntegerBig(types.U128, big.NewInt(1))
	h := &object.HashMap{Pairs: make(map[object.HashKey]object.HashPair)}
	for i, k := range []object.Object{b, stringValue("a"), a, intIndex(1), wide, &object.Boolean{Value: true}} {
		h.Pairs[k.(object.Hashable).HashKey()] = object.HashPair{Key: k, Value: intIndex(int64(i))}
	}
	assertValue(t, Entries(h), object.ARRAY_OBJ, "[(true, 5), (1, 4), (Id(1), 2), (Id(1), 0), (a, 1)]")
	assertValue(t, Entries(&object.HashMap{}), object.ARRAY_OBJ, "[]")
	assertError(t, Entries(ints()), "argument to `entries` must be HASHMAP, got ARRAY")
}
