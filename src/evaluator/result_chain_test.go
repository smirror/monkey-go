package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestReceiverCallbacks(t *testing.T) {
	for _, source := range []string{
		`some(1).map(fn(x){x+1}).andThen(fn(x){some(x*2)}) == some(4)`,
		`none().orElse(fn(){some(1)}) == some(1)`,
		`err("x").mapErr(fn(e){e.len()}) == err(1)`,
		`[1,2,3].iter().fold(4,fn(a,x){a+x}) == 10`,
		`[1,2,3].iter().find(fn(x){x>1}) == some(2)`,
		`[1,0].iter().any(fn(x){1/x==1})`,
		`![1,0].iter().all(fn(x){1/x==0})`,
	} {
		t.Run(source, func(t *testing.T) { testBooleanObject(t, evalOperatorInput(t, source), true) })
	}
}

func TestResultChains(t *testing.T) {
	for _, source := range []string{
		"ok(40).andThen(fn(x) { ok(x + 2) }) == ok(42)",
		"err(\"x\").andThen(fn(x) { missing }) == err(\"x\")",
		"ok(42).orElse(fn(e) { missing }) == ok(42)",
		"err(\"x\").orElse(fn(e) { ok(e + \"!\") }) == ok(\"x!\")",
		"err(\"x\").orElse(fn(e) { err(e) }) == err(\"x\")",
		"ok(1).andThen(fn(x) { err(x) }) == err(1)",
		"ok(ok(1)).andThen(fn(x) { x }) == ok(1)",
		"ok(1).andThen(fn(x) { ok(ok(x)) }) == ok(ok(1))",
		"let f = fn(x) { x.andThen(fn(y) { ok(y + 1) }) }; f(err(0)) == err(0)",
		"let mut n = 0; err(0).andThen(fn(x) { n += 1; ok(x) }); n == 0",
		"let mut n = 0; err(0).orElse(fn(x) { n += 1; ok(n) }) == ok(1) && n == 1",
		"let mut n = 0; let f = fn() { n += 1; fn(x) { ok(x) } }; err(0).andThen(f()); n == 1",
		"ok(42).andThen(ok) == ok(42)",
		"read_file(\"missing\").orElse(fn(e) { ok(e) }) == ok(\"permission_denied\")",
		"ok(3).andThen(fn(lazy x) { ok(x + x) }) == ok(6)",
		"let chain = fn(r, f) { r.andThen(f) }; chain(ok(1), fn(x) { return ok(x + 1); }) == ok(2)",
	} {
		t.Run(source, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, source), true)
		})
	}
}

func TestResultChainMisuse(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"err(1).andThen(2)", "callback must be a function, got INTEGER"},
		{"ok(1).orElse(fn() { ok(1) })", "wrong number of callback arguments. got=1, want=0"},
		{"ok(1).andThen(fn(x) { x })", "andThen callback must return RESULT"},
		{"err(1).orElse(fn(x) {})", "orElse callback must return RESULT"},
		{"ok(1).andThen(fn(x) { 1 / 0 })", "division by zero"},
		{"err(1).orElse(fn(x) { missing })", "identifier not found: missing"},
		{"err(1).andThen(1 / 0)", "division by zero"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkOperatorError(t, tc.source, tc.want) })
	}
}

func TestResultChainPreservesDiagnosticOrigin(t *testing.T) {
	env := object.NewEnvironment()
	evalNamed(t, "definition.mk", "let fail = fn(x) { 1 / 0 };", env)
	err := runtimeError(t, evalNamed(t, "call.mk", "ok(1).andThen(fail)", env))
	if err.Span.Source.Name != "definition.mk" {
		t.Fatalf("callback diagnostic lost source: %+v", err.Span)
	}
	if err.Message != "division by zero" {
		t.Fatalf("unexpected error: %s", err.Message)
	}
}

func TestResultChainInLoop(t *testing.T) {
	source := "let mut r = ok(0); for x in [1, 2, 3] { r = r.andThen(fn(n) { if (x == 2) { err(x) } else { ok(n + x) } }); } r == err(2)"
	testBooleanObject(t, evalOperatorInput(t, source), true)
}
