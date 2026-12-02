package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestWhileExpandsMacrosInConditionAndBody(t *testing.T) {
	input := `let ready = macro(x) { x < 3; };
let step = macro(x) { x + 1; };
let mut n = 0;
while ready(n) { n = step(n); }
n;`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 3)
}

func TestWhileMacroTemplateSubstitutesConditionAndBody(t *testing.T) {
	input := `let run = macro(limit, step) {
    let mut n = 0;
    while n < limit { n = n + step; }
    n;
};
run(3, 1) + run(5, 2);`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 9)
}

func TestWhileMacroLookupUsesBodyLocalScope(t *testing.T) {
	input := `let action = macro() { 2; };
let mut n = 0;
while n < 1 {
    let action = fn() { 7; };
    n = action();
}
n * 10 + action();`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 72)
}

func TestWhileMacroControlBoundaries(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  int64
	}{
		{`let run = macro() { while true { count = count + 1; break; } };
let mut count = 0;
for i in range(3) { run(); count = count + 10; }
count;`, 33},
		{`let relay = macro(body) { body; };
let mut n = 0;
while n < 3 { n = n + 1; relay(if (n < 3) { continue; }); break; }
n;`, 3},
		{`let relay = macro(body) { body; };
let mut n = 0;
for i in range(3) { n = n + 1; while relay(if (true) { break; }) {} n = 99; }
n;`, 1},
	} {
		t.Run(tt.input, func(t *testing.T) {
			testIntegerObject(t, evalMacroLoopInput(t, tt.input, object.NewEnvironment()), tt.want)
		})
	}
}

func TestWhileHygieneAndLazyParameters(t *testing.T) {
	checkMacroHygieneCases(t, []macroHygieneCase{
		{"while template binding stays private", `let mut n = 100;
let run = macro(limit) { let mut n = 0; while n < limit { n = n + 1; } n; };
run(3) + n;`, 103},
		{"while explicit identifier parameter", `let mut n = 0;
let run = macro(name: ident, limit) { while name < limit { name = name + 1; } };
run(n, 3); n;`, 3},
		{"while lazy condition and body", `let mut n = 0;
let run = fn(lazy ready, lazy step) { while ready { step; } };
run(n < 3, n = n + 1); n;`, 3},
		{"while template with lazy function", `let make = macro() { fn(lazy ready, lazy step) { while ready { step; } }; };
let run = make();
let mut n = 0;
run(n < 3, n = n + 1); n;`, 3},
	})
}
