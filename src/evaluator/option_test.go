package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestOptionEquality(t *testing.T) {
	for _, tc := range []equalityCase{
		{"empty", "", "none()", "none()", true},
		{"present", "", "some(1)", "some(1)", true},
		{"different", "", "some(1)", "some(2)", false},
		{"mixed numbers", "", "some(1)", "some(1.0)", true},
		{"nested", "", "some(none())", "some(none())", true},
		{"nested and absent", "", "some(none())", "none()", false},
		{"no implicit unwrapping", "", "some(1)", "1", false},
		{"unit differs from absence", "", "none()", "fn() {}()", false},
		{"reference alias", "let a = [1];", "some(a)", "some(a)", true},
		{"nested value equality", "", "some([1])", "some([1])", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkEqualityPair(t, tc)
		})
	}
}

func TestOptionPresenceAndControlFlow(t *testing.T) {
	for _, source := range []string{
		"is_some(some(false))",
		"some(fn() {}()) == some(())",
		"!is_some(none())",
		"if (is_some(none())) { false } else { true }",
		"let mut n = 0; while is_some(none()) { n += 1; break; } n == 0",
		"is_some(none()) && missing == 1 || true",
		"unwrap_or(some(false), true) == false",
		"unwrap_or(none(), 42) == 42",
		"let mut n = 0; let x = unwrap_or(some(1), n += 1); n == 1 && x == 1",
		"let x = none(); let f = fn() { x }; f() == none()",
		"let x = some(none()); !is_some(unwrap_or(x, some(1)))",
		"if (none()) { true } else { false }",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestOptionErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"some(1) + 2", "type mismatch: OPTION + INTEGER"},
		{"{none(): 1}", "unusable as hash key: OPTION"},
		{"unwrap_or(some(1), 1 / 0)", "division by zero"},
	} {
		checkOperatorError(t, tc.source, tc.want)
	}
}

func TestBooleanTruthinessUsesValue(t *testing.T) {
	env := object.NewEnvironment()
	env.Set("b", &object.Boolean{Value: false})
	testBooleanObject(t, evalNamed(t, "bool.mk", "!b", env), true)
	testIntegerObject(t, evalNamed(t, "bool.mk", "if (b) { 1 } else { 2 }", env), 2)
	env.Set("b", &object.Boolean{Value: true})
	testBooleanObject(t, evalNamed(t, "bool.mk", "!b", env), false)
}
