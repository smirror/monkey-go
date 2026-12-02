package evaluator

import (
	"monkey-go/src/object"
	"strings"
	"testing"
)

func evalMacroLoopInput(t *testing.T, input string, env *object.Environment) object.Object {
	t.Helper()
	program := parseLocatedMacroProgram(t, "macro-loops.mk", input)
	macros := object.NewEnvironment()
	DefineMacros(program, macros)
	expanded, err := ExpandMacros(program, macros)
	if err != nil {
		t.Fatal(err)
	}
	return Eval(expanded, env)
}

func TestMacroLocalLoopConsumesItsOwnControl(t *testing.T) {
	input := `let local = macro() {
    for j in range(5) {
        if (j == 1) { continue; }
        if (j == 3) { break; }
        count = count + 1;
    }
};
let mut count = 0;
for i in range(3) { local(); count = count + 10; }
count;`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 36)
}

func TestMacroArgumentControlReachesCallerLoop(t *testing.T) {
	cases := []struct {
		keyword string
		visits  int64
		effects int64
	}{
		{"break", 2, 111},
		{"continue", 3, 222},
	}
	for _, tc := range cases {
		t.Run(tc.keyword, func(t *testing.T) {
			input := `let relay = macro(x) { x; effects = effects + 1; };
let chained = macro(x) { relay(x); effects = effects + 10; };
let mut visits = 0;
let mut effects = 0;
for i in range(3) {
    visits = visits + 1;
    chained(if (i == 1) { ` + tc.keyword + `; });
    effects = effects + 100;
}
effects;`
			env := object.NewEnvironment()
			testIntegerObject(t, evalMacroLoopInput(t, input, env), tc.effects)
			visits, _ := env.Get("visits")
			testIntegerObject(t, visits, tc.visits)
		})
	}
}

func TestMacroArgumentControlCannotCrossGeneratedFunction(t *testing.T) {
	for _, keyword := range []string{"break", "continue"} {
		t.Run(keyword, func(t *testing.T) {
			input := `let invoke = macro(body) { fn() { body; visits = 99; }(); };
let mut visits = 0;
for i in range(3) {
    visits = visits + 1;
    invoke(if (true) { ` + keyword + `; });
    visits = 99;
}`
			env := object.NewEnvironment()
			err := runtimeError(t, evalMacroLoopInput(t, input, env))
			if err.Message != keyword+" outside loop" {
				t.Fatalf("unexpected generated-function boundary error: %s", err.Message)
			}
			if err.Span.Start.Offset != strings.Index(input, keyword+";") {
				t.Fatalf("control lost its caller argument location: %+v", err.Span)
			}
			checkFrameNames(t, err.Stack, []string{"<anonymous>", "invoke"})
			visits, _ := env.Get("visits")
			testIntegerObject(t, visits, 1)
		})
	}
}

func TestMacroLoopStillPropagatesReturn(t *testing.T) {
	input := `let find = macro(x) {
    for j in range(3) {
        if (j == x) { return 7; }
        continue;
    }
    99;
};
let caller = fn() { find(1); 100; };
caller();`
	testIntegerObject(t, evalMacroLoopInput(t, input, object.NewEnvironment()), 7)
}

func TestMacroLoopPreservesErrorBeforeControl(t *testing.T) {
	input := `let fail = macro() { for j in range(2) { 1 / 0; break; } };
for i in range(3) { fail(); }`
	err := runtimeError(t, evalMacroLoopInput(t, input, object.NewEnvironment()))
	if err.Message != "division by zero" {
		t.Fatalf("loop control replaced the earlier template error: %s", err.Message)
	}
	if err.Span.Start.Offset != strings.Index(input, "/") {
		t.Fatalf("template error lost its definition location: %+v", err.Span)
	}
	checkFrameNames(t, err.Stack, []string{"fail"})
}
