package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"strings"
	"testing"
)

type macroHygieneCase struct {
	name, source string
	want         int64
}

func checkMacroHygieneCases(t *testing.T, cases []macroHygieneCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expanded := expandMacroProgram(t, tc.source, object.NewEnvironment())
			testIntegerObject(t, Eval(expanded, object.NewEnvironment()), tc.want)
		})
	}
}

func TestMacroIntroducedBindingsStayPrivate(t *testing.T) {
	source := `let temp = 100;
let add = macro(value) {
	let mut temp = 1;
	let private = 9;
	temp = temp + 1;
	value + temp;
};
add(temp);`
	env := object.NewEnvironment()
	expanded := expandMacroProgram(t, source, object.NewEnvironment())
	testIntegerObject(t, Eval(expanded, env), 102)
	caller, _ := env.Get("temp")
	testIntegerObject(t, caller, 100)
	if _, exists := env.Get("private"); exists {
		t.Fatal("introduced variable escaped into the caller environment")
	}
}

func TestMacroHygienePreservesCallerSyntax(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"generated function parameter", `let x = 7;
let use = macro(value) { let x = 99; fn(x) { value + x; }(2); };
use(x);`, 9},
		{"argument declarations belong to caller", `let run = macro(body) { let saved = 99; body; };
run(if (true) { let saved = 7; }); saved;`, 7},
		{"argument assignments belong to caller", `let mut count = 0;
let twice = macro(effect) { let count = 99; effect; effect; };
twice(count = count + 1); count;`, 2},
		{"repeated argument through nested macro", `let x = 7;
let twice = macro(x) { x + x; };
let outer = macro(value) { let x = 100; twice(value); };
outer(x);`, 14},
		{"caller function shadows macro in argument", `let helper = macro(value) { value + 1; };
let outer = macro(value) { let helper = fn(value) { 99; }; value; };
fn(helper) { outer(helper(2)); }(fn(value) { value + 10; });`, 12},
	})
}

func TestMacroHygieneUsesDefinitionBindings(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"runtime helper", `let helper = fn(value) { value + 1; };
let use = macro(value) { helper(value); };
fn(helper) { use(2); }(fn(value) { 99; });`, 3},
		{"builtin ignores caller binding", `let convert = macro(value) { int(value); };
fn(int) { convert("2"); }(fn(value) { 99; });`, 2},
		{"method ignores caller binding", `let size = macro(value) { value.len(); };
fn(len) { size([1, 2]); }(fn(value) { 99; });`, 2},
		{"definition binding ignores caller binding", `let len = fn(value) { 40; };
let size = macro(value) { len(value); };
fn(len) { size([1, 2]); }(fn(value) { 99; });`, 40},
		{"free variable observes later assignment", `let mut offset = 1;
let add = macro(value) { value + offset; };
offset = 40;
fn(offset) { add(2); }(100);`, 42},
		{"free assignment updates definition binding", `let mut count = 0;
let tick = macro() { count = count + 1; };
fn(count) { tick(); }(99); count;`, 1},
		{"macro helper ignores caller function parameter", `let helper = macro(value) { value + 1; };
let outer = macro(value) { helper(value); };
fn(helper) { outer(2); }(fn(value) { 99; });`, 3},
		{"private function shadows macro only inside template", `let helper = macro(value) { value + 1; };
let outer = macro(value) { let helper = fn(value) { value * 2; }; helper(value); };
outer(3) * 10 + helper(2);`, 63},
	})
}

func TestMacroHygieneDoesNotCaptureMissingNames(t *testing.T) {
	cases := []string{
		`let use = macro() { missing; }; fn(missing) { use(); }(7);`,
		`let identity = macro(value) { let missing = 7; value; }; identity(missing);`,
	}
	for _, source := range cases {
		t.Run(source, func(t *testing.T) {
			expanded := expandMacroProgram(t, source, object.NewEnvironment())
			failure := runtimeError(t, Eval(expanded, object.NewEnvironment()))
			if failure.Message != "identifier not found: missing" {
				t.Fatalf("unexpected missing-name error: %s", failure.Message)
			}
		})
	}
}

func TestMacroHygieneRetainsRuntimeBindingRules(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"same scope let creates a new captured slot", `let use = macro() {
let temp = 1; let read = fn() { temp; }; let temp = 2; read();
}; use();`, 1},
		{"if shares template scope", `let use = macro(flag) {
let temp = 1; if (flag) { let temp = 2; } temp;
}; use(true) * 10 + use(false);`, 21},
		{"untaken declaration falls back to definition", `let temp = 10;
let use = macro(flag) { if (flag) { let temp = 2; } temp; };
use(true) * 100 + use(false);`, 210},
		{"loop keeps its own binding", `let temp = 10;
let use = macro(value) { let temp = 1; for temp in [2, 3] {} temp + value; };
use(temp);`, 11},
		{"initializer sees definition before local exists", `let temp = 10;
let use = macro() { let temp = temp + 1; temp; }; use();`, 11},
		{"recursive introduced function", `let factorial = fn(n) { 99; };
let use = macro(value) {
let factorial = fn(n) { if (n == 0) { 1; } else { n * factorial(n - 1); } };
factorial(value);
}; use(3);`, 6},
	})
}

func TestMacroHygieneKeepsExpansionClosuresIndependent(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"different expansion sites", `let make = macro(value) { let temp = value; fn() { temp; }; };
let first = make(1); let second = make(2); first() * 10 + second();`, 12},
		{"same expansion site called twice", `let make = macro(value) { let temp = value; fn() { temp; }; };
let create = fn(value) { make(value); };
let first = create(1); let second = create(2); first() * 10 + second();`, 12},
		{"same expansion site in fresh loop scope", `let make = macro(value) { let temp = value; fn() { temp; }; };
let mut closures = [];
for item in [1, 2] { closures = closures.push(make(item)); }
closures[0]() * 10 + closures[1]();`, 12},
		{"nested templates keep separate private names", `let inner = macro(value) { let temp = 20; value + temp; };
let outer = macro() { let temp = 3; inner(temp) + temp; }; outer();`, 26},
	})
}

func TestMacroIdentifierParameters(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"declaration and reference", `let define = macro(name: ident, value) { let name = value; name; };
define(answer, 42); answer;`, 42},
		{"shadows caller binding", `let answer = 1;
let define = macro(name: ident, value) { let name = value; };
define(answer, 42); answer;`, 42},
		{"forwarded identifier", `let define = macro(name: ident, value) { let name = value; };
let outer = macro(name: ident, value) { define(name, value); };
outer(answer, 42); answer;`, 42},
		{"declaration stays in caller function", `let answer = 1;
let define = macro(name: ident, value) { let name = value; };
let result = fn() { define(answer, 42); answer; }(); result * 100 + answer;`, 4201},
		{"assignment uses caller slot", `let mut answer = 1;
let assign = macro(name: ident, value) { name = value; name; };
assign(answer, 42); answer;`, 42},
		{"function binder", `let make = macro(name: ident) { fn(name) { name + 1; }; };
let add = make(value); add(6);`, 7},
		{"lazy function binder keeps its modifier", `let mut n = 0;
let make = macro(name: ident) { fn(lazy name) { name + name; }; };
let twice = make(delayed); twice(n = n + 1) * 10 + n;`, 32},
		{"loop binder", `let sum = macro(name: ident, values) {
let mut total = 0; for name in values { total = total + name; } total;
}; sum(item, [1, 2, 3]);`, 6},
		{"unused identifier is not evaluated", `let recursive = macro() { recursive(); };
let ignore = macro(name: ident, value) { 42; }; ignore(missing, recursive());`, 42},
	})
}

func TestMacroHygieneWithLazyArguments(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"forced argument keeps caller context", `let x = 7;
let use = macro(value) { let x = 99; fn(lazy delayed) { delayed; }(value); };
use(x);`, 7},
		{"repeated force updates caller", `let mut n = 0;
let twice = macro(value) { let n = 99; fn(lazy delayed) { delayed + delayed; }(value); };
let result = twice(n = n + 1); result * 10 + n;`, 32},
		{"assignment replaces generated lazy binding", `let n = 7;
let use = macro(value) { fn(lazy mut n) { n = 9; n; }(value); }; use(n) * 10 + n;`, 97},
		{"delayed caller outlives expansion", `let mut x = 7;
let make = macro(value) { let x = 99; fn(lazy delayed) { fn() { delayed; }; }(value); };
let read = make(x); x = 8; read();`, 8},
		{"delayed private value outlives expansion", `let make = macro() {
let local = 7; fn(lazy delayed) { fn() { delayed; }; }(local);
}; let read = make(); read();`, 7},
		{"delayed free helper uses definition", `let helper = fn() { 7; };
let use = macro() { fn(lazy delayed) { delayed; }(helper()); };
fn(helper) { use(); }(fn() { 99; });`, 7},
	})
}

func TestMacroIdentifierArgumentsRejectExpressions(t *testing.T) {
	arguments := []string{"1", "name + 1", "fn() { 1; }()", "[1][0]", `"answer"`}
	for _, argument := range arguments {
		t.Run(argument, func(t *testing.T) {
			macros := object.NewEnvironment()
			definition := `let define = macro(name: ident, value) { let name = value; };`
			DefineMacros(parseLocatedMacroProgram(t, "definition.mk", definition), macros)
			program := parseLocatedMacroProgram(t, "caller.mk", "define("+argument+", 42);")
			call := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			_, err := ExpandMacros(program, macros)
			report := requireMacroDiagnostic(t, err).Diagnostic()
			if !strings.Contains(report.Message, "expects identifier for parameter name") {
				t.Fatalf("unexpected identifier argument error: %s", report.Message)
			}
			if report.Kind != diagnostic.Macro {
				t.Fatalf("identifier argument error has kind %s", report.Kind)
			}
			if report.Span != call.Arguments[0].Span() {
				t.Fatalf("identifier error lost its argument source: %+v", report.Span)
			}
		})
	}
}

func TestUnusedMacroIdentifierParameterStillRequiresIdentifier(t *testing.T) {
	source := `let recursive = macro() { recursive(); };
let ignore = macro(name: ident, value) { 42; }; ignore(7, recursive());`
	macros := object.NewEnvironment()
	program := parseMacroProgram(t, source)
	DefineMacros(program, macros)
	_, err := ExpandMacros(program, macros)
	report := requireMacroDiagnostic(t, err).Diagnostic()
	if !strings.Contains(report.Message, "expects identifier for parameter name") {
		t.Fatalf("unused identifier parameter bypassed its syntax contract: %s", report.Message)
	}
}
