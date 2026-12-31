package builtin

import (
	"math"
	"math/big"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func parsedNumericValue(t *testing.T, target *types.Type, input string, success bool) object.Object {
	t.Helper()
	value := ParseNumeric(target, &object.String{Value: input})
	result, ok := value.(*object.Result)
	if !ok {
		t.Fatalf("%s.parse(%q): expected Result, got %T", target, input, value)
	}
	payload, actual := result.Get()
	if actual != success {
		t.Fatalf("%s.parse(%q): %s", target, input, result.Inspect())
	}
	return payload
}
func TestNumericParseAllIntegerBoundaries(t *testing.T) {
	for _, target := range []*types.Type{types.I8, types.I16, types.I32, types.I64, types.I128, types.U8, types.U16, types.U32, types.U64, types.U128} {
		width := target.NumericWidth()
		min := new(big.Int)
		max := new(big.Int).Lsh(big.NewInt(1), uint(width))
		if target.Signed() {
			max.Rsh(max, 1)
			min.Neg(max)
		}
		max.Sub(max, big.NewInt(1))
		for _, n := range []*big.Int{min, max} {
			payload := parsedNumericValue(t, target, n.String(), true)
			if !types.Equal(object.NumberDescriptor(payload), target) || payload.Inspect() != n.String() {
				t.Fatalf("wrong parsed boundary: %s %s", target, payload.Inspect())
			}
		}
		for _, n := range []*big.Int{new(big.Int).Sub(min, big.NewInt(1)), new(big.Int).Add(max, big.NewInt(1))} {
			if got := parsedNumericValue(t, target, n.String(), false).Inspect(); got != "overflow" {
				t.Fatalf("range: %s", got)
			}
		}
		for _, input := range []string{"", " 1", "1.0", "1e3", "0x10", "1_000", "１２", "+"} {
			if got := parsedNumericValue(t, target, input, false).Inspect(); got != "invalid_syntax" {
				t.Fatalf("syntax: %s", got)
			}
		}
		if got := parsedNumericValue(t, target, "+0001", true).Inspect(); got != "1" {
			t.Fatal(got)
		}
	}
}
func TestNumericParseFloatMatchesStrictConversion(t *testing.T) {
	for _, target := range []*types.Type{types.F32, types.F64} {
		for _, text := range []string{"1.25", "+0012", "-0.0", "-1e-999", "1.000000059604644775390625"} {
			value := parsedNumericValue(t, target, text, true)
			strict := ConvertScalar(target, &object.String{Value: text})
			a, _ := object.FloatingNumber(value)
			b, _ := object.FloatingNumber(strict)
			if math.Float64bits(a) != math.Float64bits(b) || !types.Equal(object.NumberDescriptor(value), target) {
				t.Fatalf("rounding mismatch %s %q", target, text)
			}
		}
		for _, text := range []string{"NaN", "Inf", "1.", "0x1p2", " 1", "1e+", "1_000"} {
			if got := parsedNumericValue(t, target, text, false).Inspect(); got != "invalid_syntax" {
				t.Fatal(got)
			}
		}
		if got := parsedNumericValue(t, target, "1e999", false).Inspect(); got != "overflow" {
			t.Fatal(got)
		}
	}
	assertError(t, ParseNumeric(types.I64, &object.Integer{Value: 1}), "numeric parse requires STRING")
	assertError(t, ParseNumeric(types.Text, &object.String{Value: "1"}), "parse requires a numeric target")
}

func TestDefinedNumericParseChain(t *testing.T) {
	score, _ := types.NewDefined("Score", types.U8)
	verified, _ := types.NewDefined("Verified", score)
	assertValue(t, ParseNumeric(score, stringValue("255")), object.RESULT_OBJ, "Ok(Score(255))")
	assertValue(t, ParseNumeric(verified, stringValue("42")), object.RESULT_OBJ, "Ok(Verified(Score(42)))")
	assertValue(t, ParseNumeric(verified, stringValue("256")), object.RESULT_OBJ, "Err(overflow)")
	assertValue(t, ParseNumeric(verified, stringValue("1.2")), object.RESULT_OBJ, "Err(invalid_syntax)")
	amount, _ := types.NewDefined("Amount", types.F32)
	assertValue(t, ParseNumeric(amount, stringValue("1.25")), object.RESULT_OBJ, "Ok(Amount(1.25))")
	assertValue(t, ParseNumeric(amount, stringValue("1e999")), object.RESULT_OBJ, "Err(overflow)")
}
func TestParserCapturesCheckedNominal(t *testing.T) {
	id, err := types.NewDefined("Id", types.U8)
	if err != nil {
		t.Fatal(err)
	}
	parse := NumericParser(id)
	if got := parse.Fn(&object.String{Value: "42"}).Inspect(); got != "Ok(Id(42))" {
		t.Fatal(got)
	}
	if got := parse.Fn(&object.String{Value: "256"}).Inspect(); got != "Err(overflow)" {
		t.Fatal(got)
	}
	if _, ok := parse.Fn().(*object.Error); !ok {
		t.Fatal("missing argument accepted")
	}
}
