package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestUnitLanguageValues(t *testing.T) {
	for _, source := range []string{
		"()",
		"(())",
		"fn() {}()",
		"fn() { return; 42 }()",
		"fn() { return }()",
		"fn() { return () }()",
		"if (true) { 42 }",
		"if (false) { missing }",
		"if (true) {} else { 42 }",
		"for x in [1, 2] { x }",
		"while false { missing }",
		"while true { break; }",
		"return; missing",
		"return",
	} {
		t.Run(source, func(t *testing.T) {
			value := evalOperatorInput(t, source)
			if value.Type() != object.UNIT_OBJ || value.Inspect() != "()" {
				t.Fatalf("expected Unit, got %T (%v)", value, value)
			}
		})
	}
}

func TestUnitEqualityAndPresence(t *testing.T) {
	for _, source := range []string{
		"() == ()",
		"() != none()",
		"() != false",
		"type(()) == \"UNIT\"",
		"!()",
		"if (()) { false } else { true }",
		"unwrap_or(some(()), 42) == ()",
		"unwrap_or(ok(()), 42) == ()",
		"is_some(some(()))",
		"is_ok(ok(()))",
		"error_value(err(())) == some(())",
		"let a = [()]; a[0] == () && a[1] == none()",
		"let mut n = 0; let value = if (true) { n += 1; 99 }; value == () && n == 1",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestHostUnitValuesAreEqual(t *testing.T) {
	env := object.NewEnvironment()
	env.Set("left", &object.Unit{})
	env.Set("right", &object.Unit{})
	testBooleanObject(t, evalNamed(t, "host.mk", "left == right && !left && left != none()", env), true)
	env.Set("legacy", &object.Null{})
	testBooleanObject(t, evalNamed(t, "host.mk", "legacy != left && !legacy", env), true)
}

func TestUnitControlFlow(t *testing.T) {
	for _, source := range []string{
		"let f = fn() { if (true) { return 42; } 0 }; f()",
		"let f = fn() { for x in [1] { if (true) { return 42; } } 0 }; f()",
		"let mut n = 0; while true { n = 42; if (true) { break; } n = 0; } n",
		"let mut n = 0; for x in [1, 2] { n += 21; if (true) { continue; } n = 0; } n",
		"fn(lazy x) { x }(if (true) { return 42; })",
	} {
		t.Run(source, func(t *testing.T) {
			testIntegerObject(t, evalOperatorInput(t, source), 42)
		})
	}
}

func TestUnitMisuse(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"() + 1", "type mismatch: UNIT + INTEGER"},
		{"{(): 1}", "unusable as hash key: UNIT"},
		{"[1][()]", "array index must be INTEGER, got UNIT"},
		{"if (true) { missing }", "identifier not found: missing"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkOperatorError(t, tc.source, tc.want)
		})
	}
}

func TestUnitInMacroExpansion(t *testing.T) {
	source := "let no_value = macro() { () }; let early = macro() { return; }; let f = fn() { early(); 42 }; no_value() == f()"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testBooleanObject(t, Eval(program, object.NewEnvironment()), true)
}
