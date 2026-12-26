package conformance

import (
	"fmt"
	"math"
)

// ScalarCase is the pure, unary i64 fragment shared by the runtime, LLVM
// translation and Lean checks. An input is supplied separately from its body.
type ScalarCase struct {
	Name string
	Body string
}

func (c ScalarCase) Source(x int64) string {
	return fmt.Sprintf("fn f(x:i64)->i64 { %s }; f(%d)\n", c.Body, x)
}

func ScalarInputs() []int64 {
	return []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, 41, 31415926, math.MaxInt64 - 1, math.MaxInt64}
}

func ScalarCases() []ScalarCase {
	cases := []ScalarCase{
		{"increment", "x + 1"},
		{"discard", "(x + 1) * 0"},
		{"skip", "if false { x + 1 } else { 0 }"},
		{"quotient", "x / 2"},
		{"reciprocal", "41 / x"},
		{"minByMinusOne", "x / -1"},
		{"leftFailure", "(x + 1) + (1 / 0)"},
		{"rightFailure", "(1 / 0) + (x + 1)"},
		{"guardedDivision", "if x == 0 { 0 } else { 41 / x }"},
		{"branchFault", "if x < 0 { x / -1 } else { 1 / x }"},
		{"conditionFailure", "if 1 / x == 1 { x } else { x + 1 }"},
		{"divisorOverflow", "1 / (x + 1)"},
		{"negate", "-x"},
		{"nested", "(x + 1) * 2"},
		{"join", "(if x < 0 { 1 } else { 2 }) + x"},
		{"rare", "if x == 31415926 { x + 1 } else { x }"},
	}
	// Include branches inside operands and errors on either evaluation path.
	for i, a := range []string{"x", "x + 1", "x * 2", "if x < 0 { x + 1 } else { x }"} {
		for j, b := range []string{"x + 2", "x * 0", "if x == 0 { 1 } else { x }"} {
			cases = append(cases, ScalarCase{
				fmt.Sprintf("branch%d_%d", i, j),
				fmt.Sprintf("if x < 1 { (%s) + (%s) } else { (%s) * 2 }", a, b, a),
			})
		}
	}
	return cases
}
