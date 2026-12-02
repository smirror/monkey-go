package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestTargetedLoopControl(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
	}{
		{"let mut n = 0; outer: for i in [1, 2, 3] { while true { for j in [1, 2] { n += 1; break outer; } n += 100; } n += 1000; } n", 1},
		{"let mut n = 0; outer: for i in [1, 2, 3] { while true { n += i; continue outer; } n += 100; } n", 6},
		{"let mut n = 0; let mut checks = 0; let ready = fn() { checks += 1; n < 3 }; outer: while ready() { for i in [1, 2] { n += 1; continue outer; } n += 100; } checks * 10 + n", 43},
		{"let mut n = 0; outer: for i in [1, 2] { while if (true) { n += i; continue outer; } else { false } { missing; } } n", 3},
		{"let mut n = 0; outer: for i in [1, 2] { for j in if (true) { n += i; continue outer; } else { [] } { missing; } } n", 3},
		{"let mut n = 0; outer: for i in [1, 2] { while true { n += 1; break; } n += 10; } n", 22},
		{"let mut fs = []; outer: for i in [1, 2] { fs = push(fs, fn() { i }); while true { continue outer; } } fs[0]() * 10 + fs[1]()", 12},
		{"let f = fn() { outer: while true { for i in [1] { return 42; } break outer; } 0 }; f()", 42},
	} {
		t.Run(tc.source, func(t *testing.T) {
			testIntegerObject(t, evalNamed(t, "labels.mk", tc.source, object.NewEnvironment()), tc.want)
		})
	}
}

func TestTargetedControlCannotCrossLazyBoundary(t *testing.T) {
	source := "let force = fn(lazy x) { x }; outer: while true { force(if (true) { break outer; }); }"
	err := runtimeError(t, evalNamed(t, "labels.mk", source, object.NewEnvironment()))
	if err.Message != "break target loop is not active: outer" {
		t.Fatalf("unexpected diagnostic: %s", err.Message)
	}
}

func TestMacroLabelsRemainHygienic(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
	}{
		{"let relay = macro(body) { outer: for j in [1] { body; } }; let mut n = 0; outer: for i in [1, 2] { relay(if (true) { n += i; break outer; }); n += 100; } n", 1},
		{"let run = macro() { outer: for i in [1] { while true { break outer; } } 42 }; run()", 42},
		{"let relay = macro(body) { body; }; let run = macro() { outer: for i in [1] { relay(if (true) { break outer; }); missing; } 42 }; run()", 42},
		{"let run = macro(outer: ident) { outer: while true { break outer; } 42 }; run(unused)", 42},
	} {
		t.Run(tc.source, func(t *testing.T) {
			testIntegerObject(t, evalMacroLoopInput(t, tc.source, object.NewEnvironment()), tc.want)
		})
	}
}

func TestMacroCannotRetargetCallerLabelAcrossFunction(t *testing.T) {
	source := "let run = macro(body) { fn() { outer: while true { body; break outer; } }(); }; outer: for i in [1] { run(if (true) { break outer; }); }"
	err := runtimeError(t, evalMacroLoopInput(t, source, object.NewEnvironment()))
	if err.Message != "break target loop is not active: outer" {
		t.Fatalf("unexpected diagnostic: %s", err.Message)
	}
	checkFrameNames(t, err.Stack, []string{"<anonymous>", "run"})
}

func TestTargetedLoopPropagatesRuntimeError(t *testing.T) {
	source := "outer: while true { for i in [1] { 1 / 0; break outer; } }"
	checkOperatorError(t, source, "division by zero")
}
