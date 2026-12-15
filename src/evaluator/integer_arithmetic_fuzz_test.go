package evaluator

import (
	"fmt"
	"math"
	"math/big"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"strings"
	"testing"
)

func FuzzIntegerArithmetic(f *testing.F) {
	addIntegerArithmeticSeeds(f)
	f.Fuzz(checkIntegerArithmetic)
}

func addIntegerArithmeticSeeds(f *testing.F) {
	// Keep the overflow and division boundaries in the ordinary go test run too.
	boundaries := []int64{
		math.MinInt64, math.MinInt64 + 1, -3037000500, -5, -1, 0,
		1, 3, -exactLimit - 2, -exactLimit - 1, -exactLimit, exactLimit - 1, exactLimit, exactLimit + 1, exactLimit + 2,
		3037000499, 3037000500, math.MaxInt64 - 1, math.MaxInt64,
	}
	for _, d := range []int64{2, 3, 7, 99991, 1<<26 + 1, 1<<32 - 1} {
		n := exactLimit / d * d
		for _, x := range []int64{n - 1, n, n + 1} {
			f.Add(x, d)
			f.Add(-x, d)
			f.Add(x, -d)
			f.Add(-x, -d)
		}
	}
	for _, left := range boundaries {
		for _, right := range boundaries {
			f.Add(left, right)
		}
	}
}

type integerFuzzOperation struct {
	operator  string
	evaluate  func(int64, int64) object.Object
	reference func(*big.Int, *big.Int, *big.Int) *big.Int
	zeroError string
}

func checkIntegerArithmetic(t *testing.T, left, right int64) {
	checkDivisionCandidates(t, left, right)
	operations := []integerFuzzOperation{
		{"+", evalIntegerAdd, (*big.Int).Add, ""},
		{"-", evalIntegerSubtract, (*big.Int).Sub, ""},
		{"*", evalIntegerMultiply, (*big.Int).Mul, ""},
		{"/", evalIntegerDivide, (*big.Int).Quo, "division by zero"},
		{"%", evalIntegerModulo, (*big.Int).Rem, "modulo by zero"},
	}
	for _, operation := range operations {
		operation.check(t, left, right)
	}
	checkIntegerFuzzValue(t, fmt.Sprintf("-(%d)", left), evalIntegerNegate(left),
		new(big.Int).Neg(big.NewInt(left)))
}

func (operation integerFuzzOperation) check(t *testing.T, left, right int64) {
	t.Helper()
	expression := fmt.Sprintf("%d %s %d", left, operation.operator, right)
	got := operation.evaluate(left, right)
	if right == 0 && operation.zeroError != "" {
		err := integerFuzzRuntimeError(t, expression, got)
		if err.Message != operation.zeroError {
			t.Fatalf("%s: want Monkey error %q, got %q", expression, operation.zeroError, err.Message)
		}
		return
	}
	// Unbounded arithmetic is independent of the interpreter's overflow checks.
	want := operation.reference(new(big.Int), big.NewInt(left), big.NewInt(right))
	checkIntegerFuzzValue(t, expression, got, want)
}

func checkIntegerFuzzValue(t *testing.T, expression string, got object.Object, want *big.Int) {
	t.Helper()
	if !want.IsInt64() {
		err := integerFuzzRuntimeError(t, expression, got)
		if !strings.HasPrefix(err.Message, "integer overflow") {
			t.Fatalf("%s: want integer overflow, got %q", expression, err.Message)
		}
		return
	}
	value, ok := got.(*object.Integer)
	if !ok {
		t.Fatalf("%s: want integer %s, got %T (%+v)", expression, want, got, got)
	}
	if value.Value != want.Int64() {
		t.Fatalf("%s: want %s, got %d", expression, want, value.Value)
	}
}

func integerFuzzRuntimeError(t *testing.T, expression string, got object.Object) *object.Error {
	t.Helper()
	err, ok := got.(*object.Error)
	if !ok {
		t.Fatalf("%s: want Monkey runtime error, got %T (%+v)", expression, got, got)
	}
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("%s: want runtime error, got kind %q", expression, err.Kind)
	}
	return err
}
