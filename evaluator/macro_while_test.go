package evaluator

import (
	"monkey-go/object"
	"testing"
)

func TestWhileExpandsMacrosInConditionAndBody(t *testing.T) {
	input := `let ready = macro(x) { x < 3; };
let step = macro(x) { x + 1; };
let n = 0;
while ready(n) { n = step(n); }
n;`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 3)
}

func TestWhileMacroTemplateSubstitutesConditionAndBody(t *testing.T) {
	input := `let run = macro(limit, step) {
    let n = 0;
    while n < limit { n = n + step; }
    n;
};
run(3, 1) + run(5, 2);`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 9)
}

func TestWhileMacroLookupUsesBodyLocalScope(t *testing.T) {
	input := `let action = macro() { 2; };
let n = 0;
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
let count = 0;
for i in range(3) { run(); count = count + 10; }
count;`, 33},
		{`let relay = macro(body) { body; };
let n = 0;
while n < 3 { n = n + 1; relay(if (n < 3) { continue; }); break; }
n;`, 3},
		{`let relay = macro(body) { body; };
let n = 0;
for i in range(3) { n = n + 1; while relay(if (true) { break; }) {} n = 99; }
n;`, 1},
	} {
		t.Run(tt.input, func(t *testing.T) {
			testIntegerObject(t, evalMacroLoopInput(t, tt.input, object.NewEnvironment()), tt.want)
		})
	}
}
