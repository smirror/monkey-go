package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestResultChains(t *testing.T) {
	for _, source := range []string{
		"and_then(ok(40), fn(x) { ok(x + 2) }) == ok(42)",
		"and_then(err(\"x\"), fn(x) { missing }) == err(\"x\")",
		"or_else(ok(42), fn(e) { missing }) == ok(42)",
		"or_else(err(\"x\"), fn(e) { ok(e + \"!\") }) == ok(\"x!\")",
		"or_else(err(\"x\"), fn(e) { err(e) }) == err(\"x\")",
		"and_then(ok(1), fn(x) { err(x) }) == err(1)",
		"and_then(ok(ok(1)), fn(x) { x }) == ok(1)",
		"and_then(ok(1), fn(x) { ok(ok(x)) }) == ok(ok(1))",
		"let f = fn(x) { and_then(x, fn(y) { ok(y + 1) }) }; f(err(0)) == err(0)",
		"let mut n = 0; and_then(err(0), fn(x) { n += 1; ok(x) }); n == 0",
		"let mut n = 0; or_else(err(0), fn(x) { n += 1; ok(n) }) == ok(1) && n == 1",
		"let mut n = 0; let f = fn() { n += 1; fn(x) { ok(x) } }; and_then(err(0), f()); n == 1",
		"and_then(ok(42), ok) == ok(42)",
		"or_else(read_file(\"missing\"), fn(e) { ok(e) }) == ok(\"permission_denied\")",
		"and_then(ok(3), fn(lazy x) { ok(x + x) }) == ok(6)",
		"let chain = and_then; chain(ok(1), fn(x) { return ok(x + 1); }) == ok(2)",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestResultChainMisuse(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"and_then(err(1), 2)", "callback must be a function, got INTEGER"},
		{"or_else(ok(1), fn() { ok(1) })", "wrong number of callback arguments. got=1, want=0"},
		{"and_then(ok(1), fn(x) { x })", "and_then callback must return RESULT"},
		{"or_else(err(1), fn(x) {})", "or_else callback must return RESULT"},
		{"and_then(ok(1), fn(x) { 1 / 0 })", "division by zero"},
		{"or_else(err(1), fn(x) { missing })", "identifier not found: missing"},
		{"and_then(err(1), 1 / 0)", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestResultChainPreservesDiagnosticOrigin(t *testing.T) {
	env := object.NewEnvironment()
	evalNamed(t, "definition.mk", "let fail = fn(x) { 1 / 0 };", env)
	err := runtimeError(t, evalNamed(t, "call.mk", "and_then(ok(1), fail)", env))
	if err.Span.Source.Name != "definition.mk" {
		t.Fatalf("callback diagnostic lost source: %+v", err.Span)
	}
	if err.Message != "division by zero" {
		t.Fatalf("unexpected error: %s", err.Message)
	}
}

func TestResultChainInLoop(t *testing.T) {
	source := "let mut r = ok(0); for x in [1, 2, 3] { r = and_then(r, fn(n) { if (x == 2) { err(x) } else { ok(n + x) } }); } r == err(2)"
	testBooleanObject(t, evalOperatorInput(t, source), true)
}
