package evaluator

import (
	"monkey-go/object"
	"testing"
)

func TestCollectionOptionComposition(t *testing.T) {
	for _, input := range []string{
		"[none()][0] == some(none())",
		"[none()][1] == none()",
		"first([false]) == some(false)",
		"last([none()]) == some(none())",
		"{\"key\": none()}[\"key\"] == some(none())",
		"{\"key\": none()}[\"missing\"] == none()",
		"unwrap_or([[42]][0], [])[0] == some(42)",
		"unwrap_or([1][-2], 99) == 99",
		"let a = [1, 2]; first(a) == a[0] && last(a) == a[-1]",
		"let a = [1, 2]; let total = 0; for x in a { total += x; } total == 3",
		"let n = 0; let a = fn() { n = n * 10 + 1; [42] }; let i = fn() { n = n * 10 + 2; -1 }; let got = a()[i()]; n == 12 && got == some(42)",
		"let f = fn(lazy x) { x }; f([1][-1]) == some(1)",
		"len(rest([])) == 0",
	} {
		t.Run(input, func(t *testing.T) { testBooleanObject(t, evalOperatorInput(t, input), true) })
	}
}

func TestCollectionOptionDoesNotUnwrapImplicitly(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"[1][0] + 2", "type mismatch: OPTION + INTEGER"},
		{"[[1]][0][0]", "index operator not supported: OPTION"},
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
	source := "let get = macro(a, i) { a[i]; }; get([1, 2], -1) == some(2)"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testBooleanObject(t, Eval(program, object.NewEnvironment()), true)
}
