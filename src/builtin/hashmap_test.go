package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestHashMapValueErrors(t *testing.T) {
	m := &object.HashMap{}
	assertError(t, Remove(), "wrong number of arguments to `remove`. got=0, want=2")
	assertError(t, Merge(m), "wrong number of arguments to `merge`. got=1, want=2")
	assertError(t, Remove(ints(), intIndex(1)), "remove requires HashMap")
	assertError(t, Merge(m, ints()), "merge requires two HashMaps")
	assertError(t, Merge(ints(), m), "merge requires two HashMaps")
	assertError(t, Remove(m, ints()), "unusable as hash key: ARRAY")
	assertError(t, Contains(m, ints()), "unusable as hash key: ARRAY")
	assertError(t, Contains(m, nil), "missing hash key")
}

func TestHashMapValueSharing(t *testing.T) {
	m := hashWith(intIndex(1), &object.Option{})
	empty := &object.HashMap{}
	for _, out := range []object.Object{Merge(empty, m), Merge(m, empty), Merge(m, m), Remove(m, intIndex(2))} {
		if out != m {
			t.Fatal("copied unchanged map")
		}
	}
	assertValue(t, Contains(m, intIndex(1)), object.BOOLEAN_OBJ, "true")
	assertValue(t, Contains(Remove(m, intIndex(1)), intIndex(1)), object.BOOLEAN_OBJ, "false")
	assertValue(t, Merge(m, hashWith(intIndex(1), intIndex(42))), object.HASHMAP_OBJ, "{1: 42}")
	assertValue(t, Entries(m), object.ARRAY_OBJ, "[(1, None)]")
}
