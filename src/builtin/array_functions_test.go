package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestFirstAndLast(t *testing.T) {
	array := ints(1, 2, 3)
	assertSome(t, First(array), object.INTEGER_OBJ, "1")
	assertSome(t, Last(array), object.INTEGER_OBJ, "3")
	assertNone(t, First(ints()))
	assertNone(t, Last(ints()))
	assertSome(t, First(ints(42)), object.INTEGER_OBJ, "42")
	assertSome(t, Last(ints(42)), object.INTEGER_OBJ, "42")
}

func TestRestReturnsFreshArray(t *testing.T) {
	for _, tc := range []struct {
		input *object.Array
		want  string
	}{
		{ints(), "[]"}, {ints(1), "[]"}, {ints(1, 2, 3), "[2, 3]"},
	} {
		result := Rest(tc.input)
		assertValue(t, result, object.ARRAY_OBJ, tc.want)
		if result == tc.input {
			t.Fatal("rest returned the original array")
		}
	}
}

func TestRestDoesNotShareElementSlots(t *testing.T) {
	array := ints(1, 2, 3)
	result := Rest(array).(*object.Array)
	result.Elements[0] = intIndex(99)
	assertValue(t, array, object.ARRAY_OBJ, "[1, 2, 3]")
}

func TestArrayFunctionMisuse(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   object.BuiltinFunction
	}{
		{"first", First}, {"last", Last}, {"rest", Rest},
	} {
		assertError(t, tc.fn(), "wrong number of arguments to `"+tc.name+"`. got=0, want=1")
		assertError(t, tc.fn(ints(), ints()), "wrong number of arguments to `"+tc.name+"`. got=2, want=1")
		assertError(t, tc.fn(intIndex(1)), "argument to `"+tc.name+"` must be ARRAY, got INTEGER")
	}
}
