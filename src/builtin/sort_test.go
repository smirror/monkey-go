package builtin

import (
	"math"
	"monkey-go/src/object"
	"testing"
)

func TestDefaultSort(t *testing.T) {
	for _, tc := range []struct {
		input *object.Array
		want  string
	}{
		{ints(), "[]"},
		{ints(1), "[1]"},
		{ints(3, 2, 1, 2, -1), "[-1, 1, 2, 2, 3]"},
		{&object.Array{Elements: stringArguments("日", "a", "本", "A")}, "[A, a, 日, 本]"},
		{&object.Array{Elements: []object.Object{
			intIndex(9007199254740993), &object.Float{Value: 9007199254740992}, intIndex(-1),
		}}, "[-1, 9.007199254740992e+15, 9007199254740993]"},
	} {
		original := tc.input.Inspect()
		assertValue(t, Sort(resolveTestCallback, tc.input), object.ARRAY_OBJ, tc.want)
		assertValue(t, tc.input, object.ARRAY_OBJ, original)
	}
}

func TestSortPreservesEqualElementOrder(t *testing.T) {
	a, b := intIndex(2), intIndex(2)
	array := &object.Array{Elements: []object.Object{a, intIndex(1), b, intIndex(3)}}
	sorted := Sort(resolveTestCallback, array).(*object.Array)
	if sorted.Elements[1] != a || sorted.Elements[2] != b {
		t.Fatal("sort changed the order of equal objects")
	}
	sorted.Elements[0] = intIndex(99)
	assertValue(t, array, object.ARRAY_OBJ, "[2, 1, 2, 3]")
}

func TestCustomSort(t *testing.T) {
	descending := testCallback(func(args ...object.Object) object.Object {
		return &object.Boolean{Value: args[0].(*object.Integer).Value > args[1].(*object.Integer).Value}
	})
	assertValue(t, Sort(resolveTestCallback, ints(1, 3, 2), descending), object.ARRAY_OBJ, "[3, 2, 1]")
	assertValue(t, Sort(resolveTestCallback, ints(), descending), object.ARRAY_OBJ, "[]")
}

func TestSortRejectsInvalidDefaultElements(t *testing.T) {
	for _, values := range [][]object.Object{
		{intIndex(1), stringValue("a")},
		{stringValue("a"), intIndex(1)},
		{&object.Boolean{}},
		{ints(1)},
		{None()},
	} {
		assertError(t, Sort(resolveTestCallback, &object.Array{Elements: values}), "sort requires all strings or all numbers without a comparator")
	}
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		assertError(t, Sort(resolveTestCallback, &object.Array{Elements: []object.Object{&object.Float{Value: value}}}), "non-finite float value")
	}
}

func TestSortMisuse(t *testing.T) {
	assertError(t, Sort(resolveTestCallback), "wrong number of arguments to `sort`. got=0, want=1..2")
	assertError(t, Sort(resolveTestCallback, ints(), intIndex(1), intIndex(2)), "wrong number of arguments to `sort`. got=3, want=1..2")
	assertError(t, Sort(resolveTestCallback, intIndex(1)), "argument 1 to `sort` must be ARRAY, got INTEGER")
	assertError(t, Sort(resolveTestCallback, ints(), intIndex(1)), "invalid callback")
	notBoolean := testCallback(func(...object.Object) object.Object { return intIndex(0) })
	assertError(t, Sort(resolveTestCallback, ints(1, 2), notBoolean), "sort callback must return BOOLEAN")
}
