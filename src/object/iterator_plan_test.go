package object

import "testing"

func TestIteratorPlanIndependentCursors(t *testing.T) {
	n := 0
	plan := NewIteratorPlan(&Range{Start: 0, Stop: 3, Step: 1}).Transform(func(v Object) (Object, bool) {
		n++
		return v, true
	}).Take(1)
	a, b := plan.Iterator(), plan.Iterator()
	for _, cursor := range []Iterator{a, b} {
		v, more := cursor.Next()
		if !more || v.(*Integer).Value != 0 {
			t.Fatal("wrong cursor start")
		}
		if _, more := cursor.Next(); more {
			t.Fatal("take did not short circuit")
		}
	}
	if n != 2 {
		t.Fatal("callback evaluation count", n)
	}
}

func TestIteratorFilterExhaustionAndFailure(t *testing.T) {
	source := NewIteratorPlan(&Range{Start: 0, Stop: 2, Step: 1})
	skip := source.Transform(func(v Object) (Object, bool) { return v, false }).Take(10).Iterator()
	if _, ok := skip.Next(); ok {
		t.Fatal("filtered cursor emitted a value")
	}
	if _, ok := skip.Next(); ok {
		t.Fatal("exhausted cursor restarted")
	}
	failure := &Error{Message: "stop"}
	calls := 0
	bad := source.Transform(func(v Object) (Object, bool) { return failure, true }).
		Transform(func(v Object) (Object, bool) { calls++; return v, true }).Take(10).Iterator()
	got, ok := bad.Next()
	if !ok || got != failure || calls != 0 {
		t.Fatal("upstream failure was consumed")
	}
	if _, ok := bad.Next(); ok {
		t.Fatal("cursor continued after error")
	}
}

func TestIteratorPlanIdentityAndDescription(t *testing.T) {
	p := NewIteratorPlan(&Range{Start: 0, Stop: 3, Step: 1})
	if p.Type() != "ITERATOR" || p.Inspect() != "<Iterator>" {
		t.Fatal("invalid iterator descriptor")
	}
	q := p.Take(0)
	a, _ := EqualValues(p, p)
	b, _ := EqualValues(p, q)
	if !a || b {
		t.Fatal("iterator identity changed")
	}
}
