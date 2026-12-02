package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestIndexAndGet(t *testing.T) {
	for _, tc := range []struct {
		collection, index object.Object
		kind              object.ObjectType
		want              string
	}{
		{ints(10, 20), intIndex(-1), object.INTEGER_OBJ, "20"},
		{stringValue("日本"), intIndex(-1), object.STRING_OBJ, "本"},
		{hashWith(stringValue("key"), intIndex(42)), stringValue("key"), object.INTEGER_OBJ, "42"},
	} {
		assertValue(t, Index(tc.collection, tc.index), tc.kind, tc.want)
		assertSome(t, Get(tc.collection, tc.index), tc.kind, tc.want)
	}
}

func TestIndexAndGetAbsence(t *testing.T) {
	for _, tc := range []struct {
		collection, index object.Object
	}{
		{ints(), intIndex(0)},
		{stringValue("a"), intIndex(-2)},
		{&object.HashMap{}, stringValue("missing")},
	} {
		assertNone(t, Index(tc.collection, tc.index))
		assertNone(t, Get(tc.collection, tc.index))
	}
}

func TestIndexDoesNotUnwrapStoredOption(t *testing.T) {
	stored := Some(intIndex(3))
	array := &object.Array{Elements: []object.Object{stored, None()}}
	if got := Index(array, intIndex(0)); got != stored {
		t.Fatalf("stored Option was changed: %v", got)
	}
	assertNone(t, Index(array, intIndex(1)))
	assertSome(t, Get(array, intIndex(1)), object.OPTION_OBJ, "None")
	assertNone(t, Get(array, intIndex(2)))
	assertSome(t, Get(array, intIndex(0)), object.OPTION_OBJ, "Some(3)")
}

func TestIndexAndGetErrors(t *testing.T) {
	for _, tc := range []struct {
		collection, index object.Object
		want              string
	}{
		{ints(1), stringValue("x"), "array index must be INTEGER, got STRING"},
		{stringValue("a"), &object.Boolean{}, "string index must be INTEGER, got BOOLEAN"},
		{&object.HashMap{}, ints(1), "unusable as hash key: ARRAY"},
		{intIndex(1), intIndex(0), "index operator not supported: INTEGER"},
		{&object.Array{Elements: []object.Object{&object.Null{}}}, intIndex(0), legacyLookupError},
	} {
		assertError(t, Index(tc.collection, tc.index), tc.want)
		assertError(t, Get(tc.collection, tc.index), tc.want)
	}
	assertError(t, Get(), "wrong number of arguments to `get`. got=0, want=2")
	assertError(t, Get(ints(1)), "wrong number of arguments to `get`. got=1, want=2")
	assertError(t, Get(ints(1), intIndex(0), intIndex(1)), "wrong number of arguments to `get`. got=3, want=2")
}
