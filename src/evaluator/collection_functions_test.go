package evaluator

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestCollectionFunctions(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[3, 1, 2].map(fn(x) { x * 2 })", "[6, 2, 4]"},
		{"[[1, 2], [], [3]].map(fn(x) { x.len() })", "[2, 0, 1]"},
		{"[1, 2].map(fn(lazy x) { x + x })", "[2, 4]"},
		{"[1, 2].map(fn(x) { return x + 1; })", "[2, 3]"},
		{"[1, 2].map(fn(x) {})", "[(), ()]"},
		{"[3, 1, 2].filter(fn(x) { x > 1 })", "[3, 2]"},
		{"[some(1), none()].filter(fn(x) { x.isSome() })", "[Some(1)]"},
		{"[3, 1, 2].sort()", "[1, 2, 3]"},
		{"[1, 3, 2].sort(fn(a, b) { a > b })", "[3, 2, 1]"},
		{"[[1, \"a\"], [0, \"b\"], [1, \"c\"]].sort(fn(a, b) { a[0] < b[0] })", "[[0, b], [1, a], [1, c]]"},
		{"[\"本\", \"日\", \"a\"].sort()", "[a, 日, 本]"},
		{"[1, [2, 3], none()].reverse()", "[None, [2, 3], 1]"},
		{"{\"b\": 2, \"a\": 1}.keys()", "[a, b]"},
		{"{\"b\": 2, \"a\": 1}.values()", "[1, 2]"},
		{"[].map(fn(x) { missing })", "[]"},
		{"[].filter(fn(x) { missing })", "[]"},
		{"[].sort(fn(a,b) { missing })", "[]"},
		{"[].sort()", "[]"},
		{"{}.keys()", "[]"},
		{"{}.values()", "[]"},
		{"let twice = fn(x) { x * 2 }; let m = fn(a, f) { a.map(f) }; m([1, 2], twice)", "[2, 4]"},
		{"let n = 2; [1, 2].map(fn(x) { x * n })", "[2, 4]"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			result := evalOperatorInput(t, tc.source)
			if result.Type() != object.ARRAY_OBJ {
				t.Fatalf("expected array, got %T (%v)", result, result)
			}
			if got := result.Inspect(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCollectionsPreserveValuesAndCallbackOrder(t *testing.T) {
	for _, source := range []string{
		"let a = [3, 1, 2]; a.sort(); a.reverse(); a[0] == 3 && a[1] == 1 && a[2] == 2",
		"let a = []; a.map(fn(x) { x }) == a && a.sort() == a && a.reverse() == a && a.filter(fn(x) { true }) == a",
		"let row = [1]; [row].map(fn(x) { x })[0] == row",
		"let row = [1]; [row].filter(fn(x) { true })[0] == row",
		"let mut n = 0; [1, 2, 3].map(fn(x) { n = n * 10 + x; x }); n == 123",
		"let mut n = 0; [3, 2, 1].filter(fn(x) { n = n * 10 + x; x > 1 }); n == 321",
		"let a = [9007199254740993, 9007199254740992.0].sort(); type(a[0]) == \"FLOAT\" && type(a[1]) == \"INTEGER\"",
		"let a = [1.0, 1].sort(); type(a[0]) == \"FLOAT\" && type(a[1]) == \"INTEGER\"",
		"let h = {\"z\": 42, \"a\": 1, -1: 7, true: 8}; let k = h.keys(); let v = h.values(); let mut ok = true; for i in range(k.len()) { ok = ok && h[k[i]] == v[i]; } ok",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestCollectionCallbackErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"[].map(1)", "callback must be a function, got INTEGER"},
		{"[].filter(fn() { true })", "wrong number of callback arguments. got=1, want=0"},
		{"[].sort(fn(x) { true })", "wrong number of callback arguments. got=2, want=1"},
		{"[1].map(fn(x) { x.push() })", "wrong number of arguments. got=1, want=2"},
		{"[1].filter(fn(x) { x })", "filter callback must return BOOLEAN"},
		{"[2, 1].sort(fn(a, b) { 0 })", "sort callback must return BOOLEAN"},
		{"[1, \"a\"].sort()", "sort requires all strings or all numbers without a comparator"},
		{"[1, 2].map(fn(x) { 1 / 0 })", "division by zero"},
		{"[1, 2].filter(fn(x) { missing })", "identifier not found: missing"},
		{"[2, 1].sort(fn(a,b) { 1 / 0 })", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestCallbackFailureKeepsSourceAndStops(t *testing.T) {
	env := object.NewEnvironment()
	evalNamed(t, "definition.mk", "let mut calls = 0; let fail = fn(x) { calls += 1; 1 / 0; };", env)
	err := runtimeError(t, evalNamed(t, "call.mk", "[1, 2, 3].map(fail)", env))
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("unexpected diagnostic kind: %s", err.Kind)
	}
	if err.Span.Source.Name != "definition.mk" {
		t.Fatalf("callback lost source: %+v", err.Span)
	}
	if !strings.Contains(err.Message, "division by zero") {
		t.Fatalf("incorrect message: %s", err.Message)
	}
	count, _ := env.Get("calls")
	testIntegerObject(t, count, 1)
}
