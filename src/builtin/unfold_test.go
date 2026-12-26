package builtin

import (
	"testing"

	"monkey-go/src/object"
)

func TestUnfoldCursors(t *testing.T) {
	step := testCallback(func(args ...object.Object) object.Object {
		n := args[0].(*object.Integer).Value
		if n == 2 {
			return None()
		}
		return Some(&object.Tuple{Elements: []object.Object{args[0], intIndex(n + 1)}})
	})
	plan := Unfold(resolveTestCallback, intIndex(0), step).(*object.IteratorPlan)
	first, second := plan.Iterator(), plan.Iterator()
	for _, cursor := range []object.Iterator{first, second} {
		for _, want := range []string{"0", "1"} {
			value, more := cursor.Next()
			if !more {
				t.Fatal("premature end")
			}
			assertValue(t, value, object.INTEGER_OBJ, want)
		}
		assertUnfoldDone(t, cursor)
	}
}

func assertUnfoldDone(t *testing.T, cursor object.Iterator) {
	t.Helper()
	for range 2 {
		if v, more := cursor.Next(); more || v != nil {
			t.Fatalf("cursor advanced past termination: %v", v)
		}
	}
}

func TestUnfoldInvalidStep(t *testing.T) {
	n := intIndex(1)
	assertError(t, Unfold(resolveTestCallback, n), "Iterator.unfold requires a seed and a step function")
	assertError(t, Unfold(resolveTestCallback, n, n), "invalid callback")
	failure := runtimeError("stop")
	for _, result := range []object.Object{
		failure, n, Some(n), Some(&object.Tuple{}),
		Some(&object.Tuple{Elements: []object.Object{nil, n}}),
		Some(&object.Tuple{Elements: []object.Object{n, &object.Null{}}}),
	} {
		step := testCallback(func(...object.Object) object.Object { return result })
		cursor := Unfold(resolveTestCallback, n, step).(*object.IteratorPlan).Iterator()
		value, more := cursor.Next()
		if !more || value.Type() != object.ERROR_OBJ {
			t.Fatalf("missing error for %T", result)
		}
		if result == failure && value != failure {
			t.Fatal("lost the callback error")
		}
		assertUnfoldDone(t, cursor)
	}
}
