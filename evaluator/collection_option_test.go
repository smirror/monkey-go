package evaluator

import (
	"monkey-go/object"
	"testing"
)

func TestCollectionOptionComposition(t *testing.T) {
	for _, input := range []string{
		"[none()][0] == none()",
		"[none()][1] == none()",
		"first([false]) == some(false)",
		"last([none()]) == some(none())",
		"get({\"key\": none()}, \"key\") == some(none())",
		"{\"key\": none()}[\"missing\"] == none()",
		"[[42]][0][0] == 42",
		"unwrap_or(get([1], -2), 99) == 99",
		"let a = [1, 2]; first(a) == get(a, 0) && last(a) == get(a, -1)",
		"let a = [1, 2]; let total = 0; for x in a { total += x; } total == 3",
		"let n = 0; let a = fn() { n = n * 10 + 1; [42] }; let i = fn() { n = n * 10 + 2; -1 }; let got = a()[i()]; n == 12 && got == 42",
		"let f = fn(lazy x) { x }; f([1][-1]) == 1",
		"len(rest([])) == 0",
		"[1][0] + 2 == 3",
		"type([1][0]) == \"INTEGER\"",
		"type(\"abc\"[-1]) == \"STRING\"",
		"get([none()], 0) == some(none())",
		"get([some(3)], 0) == some(some(3))",
		"[some(3)][0] == some(3)",
		"get([1], 1) == none()",
		"get(\"日本\", -1) == some(\"本\")",
		"get(\"日本\", 2) == none()",
		"get({-1: 42}, -1) == some(42)",
		"get({}, 0) == none()",
		"let get = fn(x, y) { x + y }; get(2, 3) == 5",
	} {
		t.Run(input, func(t *testing.T) { testBooleanObject(t, evalOperatorInput(t, input), true) })
	}
}

func TestExplicitOptionDoesNotUnwrapImplicitly(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"get([1], 0) + 2", "type mismatch: OPTION + INTEGER"},
		{"[1][1] + 2", "type mismatch: OPTION + INTEGER"},
		{"[some([1])][0][0]", "index operator not supported: OPTION"},
		{"{\"key\": 1}[none()]", "unusable as hash key: OPTION"},
		{"[1][1 / 0]", "division by zero"},
		{"[missing][0]", "identifier not found: missing"},
	} {
		t.Run(tc.input, func(t *testing.T) { checkOperatorError(t, tc.input, tc.want) })
	}
}

func TestCollectionLegacyNullLookup(t *testing.T) {
	const want = "collection lookup found a legacy null or nil payload; store an explicit Option or non-null value"
	for _, input := range []string{
		"[fn() {}()][0]",
		"first([fn() {}()])",
		"last(push([], fn() {}()))",
		"{\"key\": fn() {}()}[\"key\"]",
	} {
		t.Run(input, func(t *testing.T) {
			checkOperatorError(t, input, want)
		})
	}
	testBooleanObject(t, evalOperatorInput(t, "[fn() {}()][1] == none()"), true)
}

func TestMacroCollectionLookup(t *testing.T) {
	source := "let get = macro(a, i) { a[i]; }; get([1, 2], -1) == 2"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testBooleanObject(t, Eval(program, object.NewEnvironment()), true)
}
