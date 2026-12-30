package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func testCallback(fn object.BuiltinFunction) object.Object {
	return &object.Builtin{Fn: fn}
}

func resolveTestCallback(value object.Object, _ int) (Callback, *object.Error) {
	if fn, ok := value.(*object.Builtin); ok {
		return Callback(fn.Fn), nil
	}
	return nil, runtimeError("invalid callback")
}

func TestMapAndFilter(t *testing.T) {
	array := ints(3, 1, 2)
	double := testCallback(func(args ...object.Object) object.Object {
		return intIndex(args[0].(*object.Integer).Value * 2)
	})
	positive := testCallback(func(args ...object.Object) object.Object {
		return &object.Boolean{Value: args[0].(*object.Integer).Value > 1}
	})
	assertValue(t, Map(resolveTestCallback, array, double), object.ARRAY_OBJ, "[6, 2, 4]")
	assertValue(t, Filter(resolveTestCallback, array, positive), object.ARRAY_OBJ, "[3, 2]")
	assertValue(t, array, object.ARRAY_OBJ, "[3, 1, 2]")
	assertValue(t, Map(resolveTestCallback, ints(), double), object.ARRAY_OBJ, "[]")
	assertValue(t, Filter(resolveTestCallback, ints(), positive), object.ARRAY_OBJ, "[]")
}

func TestMapPreservesExplicitOptions(t *testing.T) {
	callback := testCallback(func(...object.Object) object.Object { return None() })
	assertValue(t, Map(resolveTestCallback, ints(1, 2), callback), object.ARRAY_OBJ, "[None, None]")
}

func TestMapRejectsLegacyNull(t *testing.T) {
	for _, result := range []object.Object{nil, &object.Null{}} {
		call := testCallback(func(...object.Object) object.Object { return result })
		assertError(t, Map(resolveTestCallback, ints(1), call), "map callback must return a non-null value")
	}
}

func TestFilterRequiresBoolean(t *testing.T) {
	call := testCallback(func(...object.Object) object.Object { return intIndex(1) })
	assertError(t, Filter(resolveTestCallback, ints(1), call), "filter callback must return BOOLEAN")
}

func TestHigherOrderStopsOnOriginalError(t *testing.T) {
	for _, operation := range []func(ResolveCallback, ...object.Object) object.Object{Map, Filter, Sort} {
		failure := runtimeError("callback failed")
		calls := 0
		callback := testCallback(func(...object.Object) object.Object {
			calls++
			return failure
		})
		array := ints(3, 2, 1)
		got := operation(resolveTestCallback, array, callback)
		if got != failure {
			t.Fatalf("callback diagnostic was replaced: %v", got)
		}
		if calls != 1 {
			t.Fatalf("callback ran after failure: %d times", calls)
		}
		assertValue(t, array, object.ARRAY_OBJ, "[3, 2, 1]")
	}
}

func TestHigherOrderMisuse(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   func(ResolveCallback, ...object.Object) object.Object
	}{
		{"map", Map}, {"filter", Filter},
	} {
		assertError(t, tc.fn(resolveTestCallback, ints()), "wrong number of arguments to `"+tc.name+"`. got=1, want=2")
		assertError(t, tc.fn(resolveTestCallback, intIndex(1), intIndex(2)), "argument 1 to `"+tc.name+"` must be ARRAY, got INTEGER")
		assertError(t, tc.fn(resolveTestCallback, ints(), intIndex(1)), "invalid callback")
	}
}

func TestMatrixMapCallbackContract(t *testing.T) {
	m, ok := object.NewMatrix(2, 2, []object.Object{intIndex(1), intIndex(2), intIndex(3), intIndex(4)})
	if !ok {
		t.Fatal("invalid fixture")
	}
	order := int64(0)
	callback := testCallback(func(args ...object.Object) object.Object {
		v := args[0].(*object.Integer).Value
		order = order*10 + v
		return intIndex(v * 2)
	})
	got := Map(resolveTestCallback, m, callback)
	assertValue(t, got, object.MATRIX_OBJ, "[2, 4; 6, 8]")
	if order != 1234 {
		t.Fatalf("callback order %d", order)
	}
	assertValue(t, m, object.MATRIX_OBJ, "[1, 2; 3, 4]")
	failure := runtimeError("map failed")
	calls := 0
	fail := testCallback(func(args ...object.Object) object.Object {
		calls++
		if calls == 2 {
			return failure
		}
		return args[0]
	})
	if result := Map(resolveTestCallback, m, fail); result != failure || calls != 2 {
		t.Fatalf("failure=%v calls=%d", result, calls)
	}
	assertValue(t, Map(resolveTestCallback, m, testCallback(func(...object.Object) object.Object { return None() })), object.MATRIX_OBJ, "[None, None; None, None]")
	assertError(t, Map(resolveTestCallback, m, testCallback(func(...object.Object) object.Object { return nil })), "map callback must return a non-null value")
}
