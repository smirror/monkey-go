package conformance

import "testing"

func TestElseIfEvaluationOrder(t *testing.T) {
	checkValue(t, `let mut calls = 0
        fn step() -> Option<i64> { calls += 1; [2].get(calls-1) }
        fn choose(first:Bool) {
            if first { 1 } else if let Some(x) = step() { x }
            else if calls == 2 { 3 } else { 4 } + 10
        }
        (choose(true), choose(false), choose(false), choose(false), calls)`, "(11, 12, 13, 14, 3)")
}

func TestElseIfScope(t *testing.T) {
	checkValue(t, `let x = 42
        if let Some(x) = [1].get(3) { x } else if true { x } else { 0 }`, "42")
}

func TestElseIfLoopControl(t *testing.T) {
	checkValue(t, `fn select() {
            for i in [0,1,2] {
                if i == 0 { continue } else if i == 1 { return 42 } else { break }
            }
            0
        }
        select()`, "42")
}
