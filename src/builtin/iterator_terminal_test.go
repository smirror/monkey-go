package builtin

import (
	"testing"

	"monkey-go/src/object"
)

func TestIteratorSearchStopsAtAnswer(t *testing.T) {
	items := object.NewIteratorPlan(ints(1, 2, 3))
	for _, tc := range []struct {
		name        string
		fn          func(ResolveCallback, ...object.Object) object.Object
		want, empty string
		visits      int
	}{
		{"find", Find, "Some(2)", "None", 2},
		{"any", Any, "true", "false", 2},
		{"all", All, "false", "true", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visited := 0
			isTwo := testCallback(func(a ...object.Object) object.Object {
				visited++
				return &object.Boolean{Value: a[0].(*object.Integer).Value == 2}
			})
			for i := 1; i <= 2; i++ {
				got := tc.fn(resolveTestCallback, items, isTwo)
				if got.Inspect() != tc.want || visited != i*tc.visits {
					t.Fatal(got, visited)
				}
			}
			got := tc.fn(resolveTestCallback, object.NewIteratorPlan(ints()), isTwo)
			if got.Inspect() != tc.empty || visited != 2*tc.visits {
				t.Fatal(got, visited)
			}
		})
	}
}

func TestIteratorFoldAndErrors(t *testing.T) {
	items := object.NewIteratorPlan(ints(1, 2, 3))
	appendDigit := testCallback(func(a ...object.Object) object.Object {
		return intIndex(10*a[0].(*object.Integer).Value + a[1].(*object.Integer).Value)
	})
	seed := intIndex(4)
	assertValue(t, Fold(resolveTestCallback, items, seed, appendDigit), object.INTEGER_OBJ, "4123")
	if Fold(resolveTestCallback, object.NewIteratorPlan(ints()), seed, appendDigit) != seed {
		t.Fatal("empty fold replaced seed")
	}
	assertError(t, Fold(resolveTestCallback, items, seed), "wrong number of arguments to `fold`. got=2, want=3")
	assertError(t, Find(resolveTestCallback, seed, appendDigit), "argument 1 to `find` must be ITERATOR, got INTEGER")
	assertError(t, Any(resolveTestCallback, items, seed), "invalid callback")
	assertError(t, Fold(resolveTestCallback, items, seed, seed), "invalid callback")
	assertError(t, Fold(resolveTestCallback, items, seed, testCallback(func(...object.Object) object.Object { return nil })), "fold callback must return a non-null value")
	assertError(t, All(resolveTestCallback, items, testCallback(func(...object.Object) object.Object { return seed })), "all callback must return BOOLEAN")
}

func TestIteratorTerminalPreservesFailure(t *testing.T) {
	failure := runtimeError("failure")
	items := object.NewIteratorPlan(ints(1, 2))
	broken := items.Transform(func(object.Object) (object.Object, bool) { return failure, true })
	visits := 0
	fail := testCallback(func(...object.Object) object.Object { visits++; return failure })
	for _, input := range []*object.IteratorPlan{broken, items} {
		if Find(resolveTestCallback, input, fail) != failure {
			t.Fatal("find lost diagnostic")
		}
		if Fold(resolveTestCallback, input, intIndex(0), fail) != failure {
			t.Fatal("fold lost diagnostic")
		}
	}
	if visits != 2 {
		t.Fatalf("callbacks called %d times, expected once per healthy source", visits)
	}
}
