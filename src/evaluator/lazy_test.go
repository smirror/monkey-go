package evaluator

import (
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestLazyFunctionEvaluation(t *testing.T) {
	tests := []struct {
		name, input string
		want        int64
	}{
		{"unused error", "fn(lazy x) { 42 }(1 / 0)", 42},
		{"unused undefined name", "fn(lazy x) { 42 }(missing)", 42},
		{"unused side effect", "let mut n = 0; fn(lazy x) { 42 }(n = n + 1); n", 0},
		{"name evaluated twice", "let mut n = 0; let twice = fn(lazy x) { x + x }; twice(n = n + 1) * 10 + n", 32},
		{"ordinary parameter once", "let mut n = 0; let twice = fn(x) { x + x }; twice(n = n + 1) * 10 + n", 21},
		{"mixed evaluation order", "let mut n = 0; fn(lazy a, b, lazy c) { a * 100 + b * 10 + c }(n = n + 1, n = n + 1, n = n + 1)", 213},
		{"caller scope", "let x = 7; fn(lazy y) { let x = 99; y }(x)", 7},
		{"capture caller by reference", "let mut n = 1; let f = fn(lazy x) { n = 9; x }; f(n)", 9},
		{"forward without forcing", "let ignore = fn(lazy y) { 42 }; let f = fn(lazy x) { ignore(x) }; f(1 / 0)", 42},
		{"forward and force twice", "let mut n = 0; let twice = fn(lazy y) { y + y }; let f = fn(lazy x) { twice(x) }; f(n = n + 1) * 10 + n", 32},
		{"closure outlives caller", "let make = fn(lazy x) { fn() { x } }; let f = fn(n) { make(n) }(7); f()", 7},
		{"closure observes later mutation", "let mut n = 1; let make = fn(lazy x) { fn() { x } }; let f = make(n); n = 9; f()", 9},
		{"short-circuit", "let unless = fn(condition, lazy body) { if (!condition) { body } else { 42 } }; unless(true, 1 / 0)", 42},
		{"repeat", "let mut n = 0; let repeat = fn(count, lazy body) { for i in range(count) { body; } }; repeat(3, n = n + 1); n", 3},
		{"assign replaces local binding", "let n = 7; let f = fn(lazy mut x) { x = 9; x }; f(n) * 10 + n", 97},
		{"ordinary lazy identifier", "let lazy = 3; fn(lazy) { lazy + 1 }(lazy)", 4},
		{"return belongs to delayed expression", "fn(lazy x) { x + 1 }(if (true) { return 10; })", 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evalNamed(t, "lazy.mk", tt.input, object.NewEnvironment())
			testIntegerObject(t, result, tt.want)
		})
	}
}

func TestLazyFunctionErrors(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"forced error", "fn(lazy x) { x }(1 / 0)", "division by zero"},
		{"eager error", "fn(x) { 42 }(1 / 0)", "division by zero"},
		{"eager builtin", "(1 / 0).len()", "division by zero"},
		{"arity", "fn(lazy x, y) { 42 }(1 / 0)", "wrong number of arguments. got=1, want=2"},
		{"break cannot escape", "let f = fn(lazy x) { x }; for i in range(2) { f(if (true) { break; }); }", "break outside loop"},
		{"continue cannot escape", "let f = fn(lazy x) { x }; for i in range(2) { f(if (true) { continue; }); }", "continue outside loop"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runtimeError(t, evalNamed(t, "lazy.mk", tt.input, object.NewEnvironment()))
			if err.Message != tt.want {
				t.Fatalf("error = %q, want %q", err.Message, tt.want)
			}
		})
	}
}

func TestLazyFunctionDiagnosticsAndInspect(t *testing.T) {
	env := object.NewEnvironment()
	fn := evalNamed(t, "def.mk", "let f = fn(lazy x) { x }; f", env)
	if !strings.HasPrefix(fn.Inspect(), "fn(lazy x)") {
		t.Fatalf("function inspection lost modifier: %s", fn.Inspect())
	}
	err := runtimeError(t, evalNamed(t, "call.mk", "f(1 / 0)", env))
	if err.Span.Source == nil || err.Span.Source.Name != "call.mk" || err.Span.Start.Column != 5 {
		t.Fatalf("error did not retain the argument source: %+v", err.Span)
	}
	checkFrameNames(t, err.Stack, []string{"f"})
}

func TestLazyFunctionWithMacroExpansion(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"let make = macro() { fn(lazy x) { 42 }; }; let f = make(); f(1 / 0)", 42},
		{"let inc = macro(x) { x + 1 }; fn(lazy x) { x + x }(inc(2))", 6},
		{"let fail = macro() { 1 / 0 }; fn(lazy x) { 42 }(fail())", 42},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			expanded := expandMacroProgram(t, tt.input, object.NewEnvironment())
			testIntegerObject(t, Eval(expanded, object.NewEnvironment()), tt.want)
		})
	}

	// Runtime laziness does not bypass the separate macro expansion phase.
	program := parseMacroProgram(t, "let rec = macro() { rec(); }; fn(lazy x) { 42 }(rec())")
	env := object.NewEnvironment()
	DefineMacros(program, env)
	if _, err := ExpandMacros(program, env); err == nil {
		t.Fatal("expected macro expansion error even for an unused lazy argument")
	}
}
