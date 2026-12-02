package evaluator

import (
	"math"
	"math/big"
	"math/rand"
	"monkey-go/src/object"
	"testing"
)

func TestFloatExpressions(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{"3.14", 3.14},
		{"-1.25", -1.25},
		{"1e3", 1000},
		{"0.5 + 2", 2.5},
		{"2 + 0.5", 2.5},
		{"1.5 + 2.25", 3.75},
		{"2 - 0.5", 1.5},
		{"0.5 - 2", -1.5},
		{"2 * -1.5", -3},
		{"5 / 2.0", 2.5},
		{"5.0 / 2", 2.5},
		{"1.5 + 2 * 3.0", 7.5},
		{"1e-999", 0},
		{"5e-324", math.SmallestNonzeroFloat64},
		{"1.7976931348623157e308", math.MaxFloat64},
		{"9007199254740993 + 0.0", 9007199254740992},
		{"let mut total = 0.0; for i in range(4) { total = total + i * 0.5; } total", 3},
		{"let mut x = 0.0; while x < 2 { x = x + 0.5; } x", 2},
		{"fn(x) { x / 2 }(3.0)", 1.5},
		{"[1.25, 2.5][0]", 1.25},
		{`{"pi": 3.14}["pi"]`, 3.14},
	} {
		t.Run(tc.input, func(t *testing.T) {
			checkFloatValue(t, evalOperatorInput(t, tc.input), tc.want)
		})
	}
	testIntegerObject(t, evalOperatorInput(t, "5 / 2"), 2)
	testIntegerObject(t, evalOperatorInput(t, "5 % 2"), 1)
}

func checkFloatValue(t *testing.T, got object.Object, want float64) {
	t.Helper()
	value, ok := got.(*object.Float)
	if !ok || math.Float64bits(value.Value) != math.Float64bits(want) {
		t.Fatalf("got %T (%+v), want float %g", got, got, want)
	}
}

func TestFloatComparisons(t *testing.T) {
	for _, tc := range []equalityCase{
		{"equal floats", "", "1.25", "1.250", true},
		{"signed zeros", "", "-0.0", "0.0", true},
		{"mixed zeros", "", "-0.0", "0", true},
		{"mixed exact", "", "1", "1.0", true},
		{"fractional", "", "1", "1.5", false},
		{"different type", "", "1.0", "true", false},
		{"different string", "", "1.0", `"1.0"`, false},
		{"rounding", "", "0.1 + 0.2", "0.3", false},
		{"int precision", "", "9007199254740993", "9007199254740992.0", false},
		{"upper bound", "", maxInt64Expression, "9223372036854775808.0", false},
		{"lower bound", "", minInt64Expression, "-9223372036854775808.0", true},
	} {
		t.Run(tc.name, func(t *testing.T) { checkEqualityPair(t, tc) })
	}
	for _, input := range []string{
		"9007199254740993 > 9007199254740992.0",
		"9007199254740992.0 < 9007199254740993",
		"9223372036854775807 < 9223372036854775808.0",
		minInt64Expression + " >= -9223372036854775808.0",
		"-2 < -1.5", "-1 > -1.5", "-1.5 <= -1", "1.5 >= 1",
		"1 <= 1.0", "1.0 >= 1", "!(-0.0) == false",
	} {
		t.Run(input, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, input), true)
		})
	}
	testBooleanObject(t, evalOperatorInput(t, "1.5 < 1"), false)
}

func TestFloatErrorsAndControlFlow(t *testing.T) {
	for _, tc := range []struct{ input, message string }{
		{"1.0 / 0", "division by zero"},
		{"1 / -0.0", "division by zero"},
		{"1e308 * 2", "non-finite float value"},
		{"1e308 + 1e308", "non-finite float value"},
		{"1.0 % 2", "unknown operator: FLOAT % INTEGER"},
		{"1.0 + true", "type mismatch: FLOAT + BOOLEAN"},
		{"range(3.0)", "argument 1 to `range` must be INTEGER, got FLOAT"},
		{"{1.0: 2}", "unusable as hash key: FLOAT"},
		{"{}[1.0]", "unusable as hash key: FLOAT"},
		{"[1][0.0]", "array index must be INTEGER, got FLOAT"},
	} {
		t.Run(tc.input, func(t *testing.T) { checkOperatorError(t, tc.input, tc.message) })
	}
	testBooleanObject(t, evalOperatorInput(t, "false && 1.0 / 0 == 0"), false)
	checkFloatValue(t, evalOperatorInput(t, "-0.0"), math.Copysign(0, -1))
}

func TestFloatMacroAndLazyArgument(t *testing.T) {
	expanded := expandMacroProgram(t, "let add = macro(x) { x + 0.5; }; add(1.25);", object.NewEnvironment())
	checkFloatValue(t, Eval(expanded, object.NewEnvironment()), 1.75)
	checkFloatValue(t, evalOperatorInput(t, "fn(lazy x) { x + x }(1.25)"), 2.5)
}

func TestMixedComparisonAgainstExactRational(t *testing.T) {
	rng := rand.New(rand.NewSource(196))
	for i := 0; i < 10000; i++ {
		integer := int64(rng.Uint64())
		floating := math.Float64frombits(rng.Uint64())
		if i%2 == 0 {
			floating = float64(integer)
		}
		if !isFinite(floating) {
			continue
		}
		want := new(big.Rat).SetInt64(integer).Cmp(new(big.Rat).SetFloat64(floating))
		if got := object.CompareNumbers(&object.Integer{Value: integer}, &object.Float{Value: floating}); got != want {
			t.Fatalf("compare %d to %g: got %d, want %d", integer, floating, got, want)
		}
	}
}

func TestFloatInspectRoundTrip(t *testing.T) {
	for _, v := range []float64{0, math.Copysign(0, -1), 1, -1.25, math.SmallestNonzeroFloat64, math.MaxFloat64, 1e20} {
		s := (&object.Float{Value: v}).Inspect()
		checkFloatValue(t, evalOperatorInput(t, s), v)
	}
}

func TestNonFiniteHostFloatOperands(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		env := object.NewEnvironment()
		env.Set("bad", &object.Float{Value: value})
		for _, input := range []string{"bad + 1", "1 + bad", "bad == 1", "1 < bad", "-bad"} {
			err := runtimeError(t, evalNamed(t, "host.mk", input, env))
			if err.Message != "non-finite float value" {
				t.Fatalf("%s: %s", input, err.Message)
			}
		}
	}
}
