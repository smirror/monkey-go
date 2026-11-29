package evaluator

import (
	"fmt"
	"math"
	"math/big"
	"monkey-go/diagnostic"
	"monkey-go/object"
	"strings"
	"testing"
)

func FuzzIntegerArithmetic(f *testing.F) {
	// Keep the overflow and division boundaries in the ordinary go test run too.
	boundaries := []int64{
		math.MinInt64, math.MinInt64 + 1, -3037000500, -5, -1, 0,
		1, 3, 3037000499, 3037000500, math.MaxInt64 - 1, math.MaxInt64,
	}
	for _, left := range boundaries {
		for _, right := range boundaries {
			f.Add(left, right)
		}
	}

	operations := []struct {
		operator  string
		evaluate  func(int64, int64) object.Object
		reference func(*big.Int, *big.Int, *big.Int) *big.Int
		zeroError string
	}{
		{"+", evalIntegerAdd, (*big.Int).Add, ""},
		{"-", evalIntegerSubtract, (*big.Int).Sub, ""},
		{"*", evalIntegerMultiply, (*big.Int).Mul, ""},
		{"/", evalIntegerDivide, (*big.Int).Quo, "division by zero"},
		{"%", evalIntegerModulo, (*big.Int).Rem, "modulo by zero"},
	}
	f.Fuzz(func(t *testing.T, left, right int64) {
		for _, operation := range operations {
			expression := fmt.Sprintf("%d %s %d", left, operation.operator, right)
			got := operation.evaluate(left, right)
			if right == 0 && operation.zeroError != "" {
				checkIntegerFuzzError(t, expression, got, operation.zeroError, false)
				continue
			}
			// Unbounded arithmetic is independent of the interpreter's overflow checks.
			want := operation.reference(new(big.Int), big.NewInt(left), big.NewInt(right))
			checkIntegerFuzzValue(t, expression, got, want)
		}
		checkIntegerFuzzValue(t, fmt.Sprintf("-(%d)", left), evalIntegerNegate(left),
			new(big.Int).Neg(big.NewInt(left)))
	})
}

func checkIntegerFuzzValue(t *testing.T, expression string, got object.Object, want *big.Int) {
	t.Helper()
	if !want.IsInt64() {
		checkIntegerFuzzError(t, expression, got, "integer overflow", true)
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

func checkIntegerFuzzError(t *testing.T, expression string, got object.Object, want string, prefix bool) {
	t.Helper()
	err, ok := got.(*object.Error)
	if !ok {
		t.Fatalf("%s: want Monkey error %q, got %T (%+v)", expression, want, got, got)
	}
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("%s: want runtime error, got kind %q", expression, err.Kind)
	}
	matches := err.Message == want
	if prefix {
		matches = strings.HasPrefix(err.Message, want)
	}
	if !matches {
		t.Fatalf("%s: want Monkey error %q, got %q", expression, want, err.Message)
	}
}
