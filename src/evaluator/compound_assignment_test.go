package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestCompoundAssignmentValues(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"let mut x = 1; x += 2; x", 3},
		{"let mut x = 8; x -= 2; x *= 3; x /= 4; x", 4},
		{"let mut x = -5; x %= 3", -2},
		{"let mut x = -5; x /= 2", -2},
		{"let mut x = 1; let mut y = 2; x += y *= 3; x * 10 + y", 76},
		{"let mut x = 10; x += (x = 20); x", 30},
		{"let mut n = 0; let next = fn() { n += 1; n; }; let mut x = 10; x += next(); x * 10 + n", 111},
		{"let mut total = 0; for i in range(5) { total += i; } total", 10},
		{"let mut n = 0; while n < 4 { n += 1; } n", 4},
		{"let mut x = 1; let f = fn() { x += if (true) { let mut x = 100; 2 } else { 0 }; x }; let result = f(); result * 10 + x", 1003},
		{"let mut x = 0; let f = fn(lazy mut arg) { arg += 2; arg }; f(x = x + 1) * 10 + x", 31},
		{"let mut x = 1; for i in [1] { x += if (true) { break; }; } x", 1},
		{"let f = fn() { let mut x = 1; x += if (true) { return 42; }; 0 }; f()", 42},
	} {
		t.Run(tc.input, func(t *testing.T) { testIntegerObject(t, evalOperatorInput(t, tc.input), tc.want) })
	}
	testBooleanObject(t, evalOperatorInput(t, "let mut s = \"a\"; s += \"b\"; s == \"ab\""), true)
}

func TestCompoundAssignmentFailureDoesNotStoreResult(t *testing.T) {
	for _, tc := range []struct{ input, message string }{
		{"x %= 0", "modulo by zero"},
		{"x /= 0", "division by zero"},
		{"x += true", "type mismatch: INTEGER + BOOLEAN"},
		{"x *= 9223372036854775807", "integer overflow: 2 * 9223372036854775807"},
		{"x += missing", "identifier not found: missing"},
		{"[x][0] += 1", "left side of assignment must be an identifier"},
		{"missing += (n = 1)", "identifier not found: missing"},
		{"len += (n = 1)", "identifier not found: len"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			env := object.NewEnvironment()
			evalNamed(t, "setup.mk", "let mut x = 2; let mut n = 0;", env)
			err := runtimeError(t, evalNamed(t, "assignment.mk", tc.input, env))
			if err.Message != tc.message {
				t.Fatalf("error = %q, want %q", err.Message, tc.message)
			}
			x, _ := env.Get("x")
			n, _ := env.Get("n")
			testIntegerObject(t, x, 2)
			testIntegerObject(t, n, 0)
		})
	}
}

func TestCompoundAssignmentLazyFailureSkipsRHS(t *testing.T) {
	env := object.NewEnvironment()
	input := "let mut count = 0; let f = fn(lazy mut x) { x += (count = 1); }; f(1 / 0)"
	err := runtimeError(t, evalNamed(t, "lazy.mk", input, env))
	if err.Message != "division by zero" {
		t.Fatalf("error = %q", err.Message)
	}
	count, _ := env.Get("count")
	testIntegerObject(t, count, 0)
}

func TestCompoundAssignmentMacroBindings(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"let update = macro(name: ident, value) { name += value; }; let mut x = 1; update(x, 2); x", 3},
		{"let mut offset = 1; let add = macro(x) { offset += x; }; let f = fn(offset) { add(2); offset }; let local = f(10); local * 10 + offset", 103},
		{"let identity = macro(x) { x; }; let mut x = 1; identity(x) += 2; x", 3},
	} {
		t.Run(tc.input, func(t *testing.T) {
			program := expandMacroProgram(t, tc.input, object.NewEnvironment())
			testIntegerObject(t, Eval(program, object.NewEnvironment()), tc.want)
		})
	}
}
