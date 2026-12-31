package evaluator

import "testing"

func TestIteratorReferenceExample(t *testing.T) {
	input := `let mut calls=0
let it=[1,2,3].iter().map(fn(x){calls+=1;x*2})
let before=calls
let first=it.collect();
let afterFirst=calls
let second=it.collect();
(before,first,afterFirst,first==second,calls)`
	if got := evalOperatorInput(t, input).Inspect(); got != "(0, [2, 4, 6], 3, true, 6)" {
		t.Fatal(got)
	}
	if got := evalOperatorInput(t, "range(1000000).iter().filter(fn(x){x>10}).take(3).collect()").Inspect(); got != "[11, 12, 13]" {
		t.Fatal(got)
	}
}

func TestStringIteratorPreservesInvalidUnits(t *testing.T) {
	cursor := stringUnits("a\xff雪").Iterator()
	for _, want := range []string{"a", "\xff", "雪"} {
		if value, ok := cursor.Next(); !ok || value.Inspect() != want {
			t.Fatalf("got %v, want %q", value, want)
		}
	}
	if _, ok := cursor.Next(); ok {
		t.Fatal("extra byte")
	}
}

func TestIteratorRuntimeBoundaries(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`Iterator.unfold(1,fn(n){some((n,n+1))}).take(2).collect()`, "[1, 2]"},
		{`[0,1,2].iter().flatMap(fn(n){range(n).iter()}).zip("雪🌱".iter()).enumerate().collect()`, "[(0, (0, 雪)), (1, (0, 🌱))]"},
		{`[1].iter().flatMap(fn(n){[n]}).take(0).collect()`, "[]"},
		{`"A🌱".iter().collect()`, "[A, 🌱]"},
		{"[].iter().map(fn(x){1/0}).collect()", "[]"},
		{"[1].iter().map(fn(x){1/0}).take(0).collect()", "[]"},
		{"[1,2].iter().filter(fn(x){false}).collect()", "[]"},
		{"let mut n=0;for x in [1,2,3].iter().map(fn(x){n+=1;x}){break};n", "1"},
		{"let a=[1,2];a.iter().collect()", "[1, 2]"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if got := evalOperatorInput(t, tc.source).Inspect(); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
func TestIteratorRuntimeErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`Iterator.unfold()`, "Iterator.unfold requires a seed and a step function"},
		{`Iterator.unfold(0,fn(x){some(x)}).take(1).collect()`, "Iterator.unfold step must return None or Some((item, nextState))"},
		{`Iterator.unfold(0,42).take(0)`, "callback must be a function, got INTEGER"},
		{`[1].iter().flatMap(fn(n){[n]}).collect()`, "flatMap callback must return Iterator"},
		{`[1].iter().flatMap(1).take(0)`, "callback must be a function, got INTEGER"},
		{`[1].iter().zip([true])`, "zip requires two iterators"},
		{"1.iter()", "iter requires Array, Range or String"},
		{"[1].iter().map(42)", "callback must be a function, got INTEGER"},
		{"[1].iter().filter(fn(x){x}).collect()", "filter callback must return Bool"},
		{"[1].iter().take(-1)", "take requires a nonnegative i64"},
		{"[1].iter().take(true)", "take requires a nonnegative i64"},
		{"[1].collect()", "collect requires Iterator or Stream"},
		{"[1].take(1)", "take requires Iterator or Stream"},
		{"[1].iter().map(fn(x){x/0}).filter(fn(x){true}).collect()", "division by zero"},
		{"for x in [1].iter().map(fn(x){x/0}) {}", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}
