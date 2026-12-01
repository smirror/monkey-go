package evaluator

import "testing"

func TestResultEquality(t *testing.T) {
	for _, tc := range []equalityCase{
		{"success", "", "ok(1)", "ok(1.0)", true},
		{"failure", "", "err(\"x\")", "err(\"x\")", true},
		{"different tag", "", "ok(1)", "err(1)", false},
		{"different payload", "", "err(1)", "err(2)", false},
		{"nested", "", "ok(err(none()))", "ok(err(none()))", true},
		{"not an Option", "", "ok(1)", "some(1)", false},
		{"not a raw value", "", "ok(1)", "1", false},
		{"reference", "let a = [1];", "ok(a)", "ok(a)", true},
		{"different references", "", "ok([1])", "ok([1])", false},
	} {
		t.Run(tc.name, func(t *testing.T) { checkEqualityPair(t, tc) })
	}
}

func TestResultValuesInPrograms(t *testing.T) {
	for _, source := range []string{
		"let r = err(\"missing\"); if (is_ok(r)) { false } else { error_value(r) == some(\"missing\") }",
		"unwrap_or(ok(false), true) == false",
		"error_value(ok(42)) == none()",
		"type(err(\"x\")) == \"RESULT\"",
		"let f = fn() { err(\"x\") }; let g = fn() { f() }; g() == err(\"x\")",
		"let a = [err(1), ok(2)]; a[0] == err(1) && a[1] == ok(2)",
		"let n = 0; unwrap_or(ok(1), n += 1); n == 1",
		"let x = err(1); x; true",
		"read_file(\"a\") == err(\"permission_denied\")",
		"write_file(\"a\", \"b\") == err(\"permission_denied\")",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestResultDoesNotCatchDiagnostics(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"ok(1 / 0)", "division by zero"},
		{"err(missing)", "identifier not found: missing"},
		{"ok(fn() {}())", "ok requires an ordinary non-null value"},
		{"ok(1) + 2", "type mismatch: RESULT + INTEGER"},
		{"{err(1): 2}", "unusable as hash key: RESULT"},
		{"read_file(1)", "argument 1 to `read_file` must be STRING, got INTEGER"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}
