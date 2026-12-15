package evaluator

import (
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestBindingAndCaptureSemantics(t *testing.T) {
	tests := []struct {
		source string
		want   int64
	}{
		{"let x = 1; let f = fn() { x }; let x = 2; f() * 10 + x", 12},
		{"let mut x = 1; let f = fn() { x += 1 }; let x = 9; f() * 10 + x", 29},
		{"let x = 10; let x = x + 1; x", 11},
		{"let mut n = 0; let next = fn() { n += 1 }; next(); next(); n", 2},
		{"let mut x = 1; let old = fn() { x }; x = if (true) { let x = 9; 2 } else { 0 }; old() * 10 + x", 29},
		{"let mut fs = []; for i in [1, 2, 3] { fs = fs.push(fn() { i }); } fs[0]() * 100 + fs[1]() * 10 + fs[2]()", 123},
		{"let mut n = 0; let mut fs = []; while n < 3 { let value = n; fs = fs.push(fn() { value }); n += 1; } fs[0]() * 100 + fs[1]() * 10 + fs[2]()", 12},
		{"let mut fs = []; let delay = fn(lazy x) { fn(){x} }; for i in range(3) { let a=i+1; let b=a+2; fs=fs.push(delay(i*10+b)) }; fs[0]()+fs[1]()+fs[2]()", 42},
		{"let outer = 9; fn(mut x) { x += 1; x }(outer) * 10 + outer", 109},
		{"let mut total = 0; for mut i in [1, 2] { i += 10; total += i; } total", 23},
		{"let mut n = 0; fn(lazy mut x) { x += 2; x }(n += 1) * 10 + n", 31},
		{"let x = 1; let make = fn(lazy y) { fn() { y } }; let f = make(x); let x = 2; f() * 10 + x", 12},
		{"let fact = fn(n) { if (n == 0) { 1 } else { n * fact(n - 1) } }; let old = fact; let fact = fn(n) { 99 }; old(4)", 24},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			testIntegerObject(t, evalNamed(t, "binding.mk", tt.source, object.NewEnvironment()), tt.want)
		})
	}
}

func TestImmutableAssignmentRejectsBeforeEffects(t *testing.T) {
	for _, source := range []string{
		"x = (n += 1)", "x += (n += 1)", "missing = (n += 1)",
		"fn(x) { x = (n += 1) }(0)", "fn(lazy x) { x += (n += 1) }(n += 1)",
		"for x in [1] { x = (n += 1); }",
	} {
		t.Run(source, func(t *testing.T) {
			env := object.NewEnvironment()
			evalNamed(t, "setup.mk", "let x = 1; let mut n = 0;", env)
			err := runtimeError(t, evalNamed(t, "binding.mk", source, env))
			want := "cannot assign to immutable binding: x"
			if strings.HasPrefix(source, "missing") {
				want = "identifier not found: missing"
			}
			if err.Message != want || err.Span.Source.Name != "binding.mk" {
				t.Fatalf("unexpected diagnostic: %+v", err)
			}
			n, _ := env.Get("n")
			testIntegerObject(t, n, 0)
			x, _ := env.Get("x")
			testIntegerObject(t, x, 1)
		})
	}
}

func TestBindingScopeBoundaries(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let f = fn() { x }; let x = 1; f()", "identifier not found: x"},
		{"let mut n = 0; while n < 2 { if (n == 0) { let local = 1; } local; n += 1; }", "identifier not found: local"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			err := runtimeError(t, evalNamed(t, "scope.mk", tc.source, object.NewEnvironment()))
			if err.Message != tc.message {
				t.Fatalf("got %q, want %q", err.Message, tc.message)
			}
		})
	}
}

func TestMacroPreservesMutableBinder(t *testing.T) {
	source := "let increment = macro(name: ident) { fn(mut name) { name += 1; name }; }; increment(x)(41)"
	program := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(program, object.NewEnvironment()), 42)
	source = "let update = macro(name: ident) { name += 1; }; let x = 0; update(x)"
	program = expandMacroProgram(t, source, object.NewEnvironment())
	err := runtimeError(t, Eval(program, object.NewEnvironment()))
	if err.Message != "cannot assign to immutable binding: x" {
		t.Fatalf("unexpected macro assignment diagnostic: %s", err.Message)
	}
}

func TestBuiltinNamesAreIndependent(t *testing.T) {
	names := BuiltinNames()
	first := names[0]
	names[0] = "overwritten"
	if BuiltinNames()[0] != first {
		t.Fatal("host mutation changed the registered builtin names")
	}
}

func TestLookupBuiltinVisibility(t *testing.T) {
	env := object.NewEnvironment()
	for _, name := range BuiltinNames() {
		if lookupBuiltin(name, env) != builtins[name] {
			t.Fatalf("missing builtin %q", name)
		}
	}
	if _, ok := lookupBuiltin("split", env).(*object.Error); !ok {
		t.Fatal("receiver method available as a free function")
	}
	local := &object.Builtin{}
	env = object.NewEnvironmentWithBuiltins(map[string]*object.Builtin{"float": local})
	if lookupBuiltin("float", env) != local {
		t.Fatal("missing session override")
	}
}
