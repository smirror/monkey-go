package evaluator

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"testing"
)

func TestStringOperationsInPrograms(t *testing.T) {
	for _, source := range []string{
		"\"a,,b\".split(\",\")[1] == \"\"",
		"\"日本🙂\".split(\"\").len() == \"日本🙂\".len()",
		"\"猫と猫\".replace(\"猫\", \"犬\") == \"犬と犬\"",
		"\"\\t\\n　abc \".trim() == \"abc\"",
		"\"école\".upper() == \"ÉCOLE\"",
		"\"ÉCOLE\".lower() == \"école\"",
		"\"こんにちは\"[1] == \"ん\"",
		"\"日🙂本\"[1] == \"🙂\"",
		"\"é\"[1] == \"́\"",
		"\"abc\"[\"abc\".len() - 1] == \"c\"",
		"{\"日\": 42}[\"日本\"[0]] == 42",
		"\"日\"[1] == none()",
		"\"\"[0] == none()",
		"\"abc\"[-1] == \"c\"",
		"\"abc\"[-2] == \"b\"",
		"\"abc\"[-3] == \"a\"",
		"\"abc\"[-4] == none()",
		"\"日🙂本\"[-2] == \"🙂\"",
		"\"\"[-1] == none()",
		"\"abc\".get(-1).unwrapOr(\"?\") == \"c\"",
		"\"abc\"[(-9223372036854775807 - 1)] == none()",
		"\"日\".get(1).unwrapOr(\"?\") == \"?\"",
		"let ch = \"日\".get(2); if (!ch.isSome()) { true } else { false }",
		"let s = \"ab\"; let f = fn(x) { x.upper() }; f(s) == \"AB\" && s == \"ab\"",
		"let mut n = 0; let next = fn() { n += 1; 1 }; \"abc\"[next()]; n == 1",
		"let split = fn(a, b) { a }; split(\"x\", \"y\") == \"x\"",
		"let s = \"abc\"; let f = fn(lazy value) { value }; f(s[1]) == \"b\"",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestStringOperationsErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"\"a\".split()", "wrong number of arguments to `split`. got=1, want=2"},
		{"\"a\".replace(1, \"b\")", "argument 2 to `replace` must be STRING, got INTEGER"},
		{"[].first().upper()", "argument 1 to `upper` must be STRING, got OPTION"},
		{"\"a\"[0.0]", "string index must be INTEGER, got FLOAT"},
		{"\"a\"[true]", "string index must be INTEGER, got BOOLEAN"},
		{"\"a\"[1 / 0]", "division by zero"},
		{"missing.trim()", "identifier not found: missing"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkOperatorError(t, tc.source, tc.want)
		})
	}
}

func TestStringIndexDiagnostic(t *testing.T) {
	env := object.NewEnvironment()
	err := runtimeError(t, evalNamed(t, "index.mk", "\"日本\"[true]", env))
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("unexpected kind: %s", err.Kind)
	}
	if err.Span.Source.Name != "index.mk" {
		t.Fatalf("unexpected source: %+v", err.Span)
	}
	if err.Span.Start.Column != 1 {
		t.Fatalf("unexpected location: %+v", err.Span)
	}
}
