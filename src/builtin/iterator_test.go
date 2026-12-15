package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestIteratorCombinationBuiltins(t *testing.T) {
	plan := object.NewIteratorPlan(&object.Range{Stop: 2, Step: 1})
	fn := testCallback(func(args ...object.Object) object.Object { return plan.Take(args[0].(*object.Integer).Value) })
	expanded := FlatMap(resolveTestCallback, plan, fn)
	pairs := Zip(Enumerate(plan), expanded).(*object.IteratorPlan).Iterator()
	v, ok := pairs.Next()
	if !ok || v.Inspect() != "((0, 0), 0)" {
		t.Fatal(v)
	}
	if _, ok := pairs.Next(); ok {
		t.Fatal("unexpected extra pair")
	}
	assertError(t, Enumerate(), "enumerate requires one receiver")
	assertError(t, Enumerate(fn), "enumerate requires Iterator")
	assertError(t, Zip(plan), "zip requires two iterators")
	assertError(t, Zip(plan, fn), "zip requires two iterators")
	assertError(t, FlatMap(resolveTestCallback, plan), "flatMap requires one function")
	assertError(t, FlatMap(resolveTestCallback, fn, plan), "flatMap requires Iterator")
	assertError(t, FlatMap(resolveTestCallback, plan, plan), "invalid callback")
}
