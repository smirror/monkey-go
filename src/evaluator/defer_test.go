package evaluator

import (
	"bytes"
	"monkey-go/src/object"
	"testing"
)

func TestDeferRegistrationAndExit(t *testing.T) {
	for _, tc := range []struct{ name, source, want, output string }{
		{"call and block", `fn demo() {
			let mut x = 1;
			defer print(x);
			defer { print(x); print("done"); x = 9; () }
			x = 2; x
		} demo()`, "2", "2\ndone\n1\n"},
		{"callee and arguments", `fn choose() {
			print(1); fn(x, lazy y, lazy z) { print(x); print(y); print(y) }
		} fn f() {
			let mut n = 1;
			defer choose()(n += 1, n += 1, 1 / 0);
			print(n); n = 4; return n;
		} f()`, "4", "1\n2\n2\n5\n6\n"},
		{"labeled transfers", `fn f() {
			defer print("end");
			outer: for i in range(3) {
				defer print(i);
				while true {
					defer print("inner");
					if i == 0 { defer print("branch"); continue outer; }
					break outer;
				}
			}
			print("after")
		} f()`, "()", "branch\ninner\n0\ninner\n1\nafter\nend\n"},
		{"return during registration", `fn f() {
			defer print(1);
			defer print(if true { return 7; });
			print(2)
		} f()`, "7", "1\n"},
		{"macro generated closure", `let make = macro(x) {
			fn() { defer print(x); defer { print(2) } print(3) }
		}; let f = make(1); f()`, "()", "3\n2\n1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			result := evalMacroLoopInput(t, tc.source, NewRuntimeEnvironment(&out, nil))
			if result.Inspect() != tc.want || out.String() != tc.output {
				t.Fatalf("result = %s, output = %q", result.Inspect(), out.String())
			}
		})
	}
}

func TestDeferFailures(t *testing.T) {
	var out bytes.Buffer
	env := NewRuntimeEnvironment(&out, nil)
	failure := runtimeError(t, evalNamed(t, "defer.mk", `fn f() {
		defer print("last");
		defer { 1 % 0 }
		defer { defer print("nested"); missing }
		defer print(1 / 0);
		print("unreachable")
	} f()`, env))
	reports := failure.Diagnostics()
	want := []string{"division by zero", "identifier not found: missing", "modulo by zero"}
	if len(reports) != len(want) {
		t.Fatal(reports)
	}
	for i, report := range reports {
		if report.Message != want[i] || report.Span.Start.Line != 5-i {
			t.Fatalf("diagnostic %d: %+v", i, report)
		}
	}
	testIntegerObject(t, evalNamed(t, "next.mk", "42", env), 42)
	if out.String() != "nested\nlast\n" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestDeferUncheckedUnit(t *testing.T) {
	for _, stmt := range []string{"defer ok(1);", "defer { 42 }", "defer i64.parse(\"1\");", "defer xs.len();"} {
		var out bytes.Buffer
		input := `fn f() { let xs = [1]; defer print(2); ` + stmt + ` print(1) } f()`
		failure := runtimeError(t, evalNamed(t, "defer.mk", input, NewRuntimeEnvironment(&out, nil)))
		if failure.Message != "deferred call must return Unit" || out.String() != "1\n2\n" {
			t.Fatalf("%s: %+v, output = %q", stmt, failure, out.String())
		}
	}
}

func TestDeferMacroBoundary(t *testing.T) {
	for _, source := range []string{
		`let m = macro() { return (); }; fn f() { defer { m() } }`,
		`let m = macro() { print(1) }; fn f() { defer m(); }`,
	} {
		program := parseMacroProgram(t, source)
		env := object.NewEnvironment()
		DefineMacros(program, env)
		if _, err := ExpandMacros(program, env); err == nil {
			t.Fatalf("invalid expansion accepted: %s", source)
		}
	}
	input := `let m = macro() { fn() { return (); }() }; fn f() { defer { m() } } f()`
	if result := evalMacroLoopInput(t, input, object.NewEnvironment()); result != UNIT {
		t.Fatal(result.Inspect())
	}
}

func TestDeferUncheckedResultDiscard(t *testing.T) {
	for _, expr := range []string{
		`ok(1);`, `if true { err(1) }`, `for i in [1] { ok(i) }`,
		`let mut active = true; while active { active = false; err(1) }`, `if true { ok(1); () } else { () }`,
	} {
		var out bytes.Buffer
		source := `fn f() { defer print(1); defer { ` + expr + ` print(2) } print(3) } f()`
		err := runtimeError(t, evalNamed(t, "discard.mk", source, NewRuntimeEnvironment(&out, nil)))
		if err.Message != "cannot implicitly discard Result in a defer block" || out.String() != "3\n1\n" {
			t.Fatalf("%s: %+v, output = %q", expr, err, out.String())
		}
	}
	input := `fn f() { defer {
		let mut r = ok(1); r = err(2);
		fn g() { ok(3); () } g();
		let x = if true { r } else { ok(4) }; print(x)
	} } f()`
	var out bytes.Buffer
	if value := evalNamed(t, "retain.mk", input, NewRuntimeEnvironment(&out, nil)); value != UNIT || out.String() != "Err(2)\n" {
		t.Fatalf("value = %s, output = %q", value.Inspect(), out.String())
	}
}
