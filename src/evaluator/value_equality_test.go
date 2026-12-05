package evaluator

import "testing"

func TestStructuralCollectionEquality(t *testing.T) {
	for _, source := range []string{
		"[1, [2, 3]] == [1.0, [2, 3]]",
		"[1, 2] != [2, 1]",
		"{\"a\": 1, \"b\": [2]} == {\"b\": [2.0], \"a\": 1.0}",
		"{\"a\": 1} != {\"b\": 1}",
		"{\"a\": 1} != {\"a\": 2}",
		"some([ok(1)]) == some([ok(1.0)])",
		"ok([1]) != err([1])",
		"let f = fn() { 1 }; [f] == [f] && [f] != [fn() { 1 }]",
		"let a = [3, 2, 1]; let f = fn(x) { x.sort() }; f(a) == [1, 2, 3] && a == [3, 2, 1]",
		"let a = [1, [2]]; let mut b = a; b = b.push(3); a == [1, [2]] && b == [1, [2], 3]",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}
