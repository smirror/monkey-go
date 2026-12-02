package types

import "testing"

func TestBinaryOperatorRules(t *testing.T) {
	for _, tc := range []struct {
		op                  string
		left, right, result *Type
		mode                Evaluation
	}{
		{"+", I64, I64, I64, Direct},
		{"/", I64, F64, F64, PromoteLeftToFloat},
		{"*", F64, I64, F64, PromoteRightToFloat},
		{"-", F64, F64, F64, Direct},
		{"%", I64, I64, I64, Direct},
		{"==", I64, F64, Bool, ExactNumericComparison},
		{"<=", F64, I64, Bool, ExactNumericComparison},
		{"+", Text, Text, Text, Direct},
		{"!=", UnitType, NoneType, Bool, Direct},
		{"&&", I64, UnitType, Bool, ShortCircuit},
	} {
		result, err := Binary(tc.op, tc.left, tc.right)
		if err != nil {
			t.Fatal(err)
		}
		if !Equal(result.Result, tc.result) || result.Evaluation != tc.mode {
			t.Errorf("wrong operation: %s %s %s -> %+v", tc.left, tc.op, tc.right, result)
		}
	}
}

func TestUnsupportedOperators(t *testing.T) {
	f32, _ := Numeric(Float, 32, false)
	for _, tc := range []struct {
		op          string
		left, right *Type
	}{
		{"%", I64, F64}, {"+", I64, Bool}, {"<", Text, Text},
		{"+", f32, f32}, {"+", FreshVariable(), I64},
		{"+", joined(t, I64, NoneType), I64},
	} {
		if _, err := Binary(tc.op, tc.left, tc.right); err == nil {
			t.Errorf("unsupported operation accepted: %s %s %s", tc.left, tc.op, tc.right)
		}
	}
}

func TestExplicitConversions(t *testing.T) {
	f32, _ := Numeric(Float, 32, false)
	if !ExplicitConversion(Text, I64) || !ExplicitConversion(Bool, F64) {
		t.Fatal("scalar conversion rejected")
	}
	if ExplicitConversion(UnitType, Text) || ExplicitConversion(I64, f32) {
		t.Fatal("unsupported conversion accepted")
	}
}

func TestUnaryOperators(t *testing.T) {
	if _, err := Unary("-", Bool); err == nil {
		t.Fatal("invalid negation accepted")
	}
	if result, err := Unary("!", UnitType); err != nil || !Equal(result.Result, Bool) {
		t.Fatal("current truthiness rule changed")
	}
}
