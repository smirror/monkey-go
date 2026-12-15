package object

import (
	"math"
	"testing"
)

func TestIteratorPairsHaveIndependentCursors(t *testing.T) {
	seq := NewIteratorPlan(&Range{Start: 1, Stop: 4, Step: 1})
	plan := seq.Zip(seq.Take(2)).Enumerate()
	a, b := plan.Iterator(), plan.Iterator()
	for _, want := range []string{"(0, (1, 1))", "(1, (2, 2))"} {
		for _, cursor := range []Iterator{a, b} {
			v, ok := cursor.Next()
			if !ok || v.Inspect() != want {
				t.Fatalf("got %v, want %s", v, want)
			}
		}
	}
	for range 2 {
		if v, ok := a.Next(); ok || v != nil {
			t.Fatal("zip restarted", v)
		}
	}
}

func TestEnumerationOverflow(t *testing.T) {
	n := enumeration(math.MaxInt64)
	if pair, _ := n.pair(&Integer{}); pair.Inspect() != "(9223372036854775807, 0)" {
		t.Fatal(pair)
	}
	if err, _ := n.pair(&Integer{}); err.(*Error).Message != "enumerate index exceeds i64" {
		t.Fatal(err)
	}
}

func TestCombinedCursorStopsAfterFailure(t *testing.T) {
	items := NewIteratorPlan(&Range{Stop: 2, Step: 1})
	failure := &Error{Message: "stop"}
	bad := items.Transform(func(Object) (Object, bool) { return failure, true })
	for _, plan := range []*IteratorPlan{
		bad.Zip(items), items.Zip(bad),
		bad.FlatMap(func(Object) Object { t.Fatal("unexpected callback"); return items }),
		items.FlatMap(func(Object) Object { return failure }),
		items.FlatMap(func(Object) Object { return bad }),
	} {
		cursor := plan.Iterator()
		if v, ok := cursor.Next(); !ok || v != failure {
			t.Fatal(v)
		}
		if v, ok := cursor.Next(); ok || v != nil {
			t.Fatal(v)
		}
	}
	invalid := items.FlatMap(func(v Object) Object { return v })
	if v, _ := invalid.Iterator().Next(); v.(*Error).Message != "flatMap callback must return Iterator" {
		t.Fatal(v)
	}
}

func TestFlatMapBoundsNestedExpansionOnly(t *testing.T) {
	seq := NewIteratorPlan(&Range{Stop: maxFlatMapDepth * 2, Step: 1})
	empty := seq.Take(0)
	nested := seq.FlatMap(func(v Object) Object {
		if v.(*Integer).Value > maxFlatMapDepth {
			return seq.Take(1)
		}
		return empty
	})
	if v, ok := nested.Iterator().Next(); !ok || v.(*Integer).Value != 0 {
		t.Fatal(v)
	}
	var cycle *IteratorPlan
	cycle = seq.FlatMap(func(Object) Object { return seq.Zip(cycle) })
	if v, _ := cycle.Iterator().Next(); v.(*Error).Message != "flatMap nesting limit exceeded" {
		t.Fatal(v)
	}
}
