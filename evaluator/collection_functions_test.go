package evaluator

import (
	"monkey-go/diagnostic"
	"monkey-go/object"
	"strings"
	"testing"
)

func TestCollectionFunctions(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"map([3, 1, 2], fn(x) { x * 2 })", "[6, 2, 4]"},
		{"map([[1, 2], [], [3]], len)", "[2, 0, 1]"},
		{"map([1, 2], fn(lazy x) { x + x })", "[2, 4]"},
		{"map([1, 2], fn(x) { return x + 1; })", "[2, 3]"},
		{"filter([3, 1, 2], fn(x) { x > 1 })", "[3, 2]"},
		{"filter([some(1), none()], is_some)", "[Some(1)]"},
		{"sort([3, 1, 2])", "[1, 2, 3]"},
		{"sort([1, 3, 2], fn(a, b) { a > b })", "[3, 2, 1]"},
		{"sort([[1, \"a\"], [0, \"b\"], [1, \"c\"]], fn(a, b) { a[0] < b[0] })", "[[0, b], [1, a], [1, c]]"},
		{"sort([\"本\", \"日\", \"a\"])", "[a, 日, 本]"},
		{"reverse([1, [2, 3], none()])", "[None, [2, 3], 1]"},
		{"keys({\"b\": 2, \"a\": 1})", "[a, b]"},
		{"values({\"b\": 2, \"a\": 1})", "[1, 2]"},
		{"map([], fn(x) { missing })", "[]"},
		{"filter([], fn(x) { missing })", "[]"},
		{"sort([], fn(a,b) { missing })", "[]"},
		{"sort([])", "[]"},
		{"keys({})", "[]"},
		{"values({})", "[]"},
		{"let twice = fn(x) { x * 2 }; let m = map; m([1, 2], twice)", "[2, 4]"},
		{"let n = 2; map([1, 2], fn(x) { x * n })", "[2, 4]"},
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
		"let a = [3, 1, 2]; sort(a); reverse(a); a[0] == 3 && a[1] == 1 && a[2] == 2",
		"let a = []; map(a, fn(x) { x }) != a && sort(a) != a && reverse(a) != a && filter(a, fn(x) { true }) != a",
		"let row = [1]; map([row], fn(x) { x })[0] == row",
		"let row = [1]; filter([row], fn(x) { true })[0] == row",
		"let n = 0; map([1, 2, 3], fn(x) { n = n * 10 + x; x }); n == 123",
		"let n = 0; filter([3, 2, 1], fn(x) { n = n * 10 + x; x > 1 }); n == 321",
		"let a = sort([9007199254740993, 9007199254740992.0]); type(a[0]) == \"FLOAT\" && type(a[1]) == \"INTEGER\"",
		"let a = sort([1.0, 1]); type(a[0]) == \"FLOAT\" && type(a[1]) == \"INTEGER\"",
		"let h = {\"z\": 42, \"a\": 1, -1: 7, true: 8}; let k = keys(h); let v = values(h); let ok = true; for i in range(len(k)) { ok = ok && h[k[i]] == v[i]; } ok",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestCollectionCallbackErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"map([], 1)", "callback must be a function, got INTEGER"},
		{"filter([], fn() { true })", "wrong number of callback arguments. got=1, want=0"},
		{"sort([], fn(x) { true })", "wrong number of callback arguments. got=2, want=1"},
		{"map([1], push)", "wrong number of arguments. got=1, want=2"},
		{"map([1], fn(x) {})", "map callback must return a non-null value"},
		{"filter([1], fn(x) { x })", "filter callback must return BOOLEAN"},
		{"sort([2, 1], fn(a, b) { 0 })", "sort callback must return BOOLEAN"},
		{"sort([1, \"a\"])", "sort requires all strings or all numbers without a comparator"},
		{"map([1, 2], fn(x) { 1 / 0 })", "division by zero"},
		{"filter([1, 2], fn(x) { missing })", "identifier not found: missing"},
		{"sort([2, 1], fn(a,b) { 1 / 0 })", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestCallbackFailureKeepsSourceAndStops(t *testing.T) {
	env := object.NewEnvironment()
	evalNamed(t, "definition.mk", "let calls = 0; let fail = fn(x) { calls += 1; 1 / 0; };", env)
	err := runtimeError(t, evalNamed(t, "call.mk", "map([1, 2, 3], fail)", env))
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
