package types

import "testing"

func TestDefinedScalarBaseChain(t *testing.T) {
	first, second := scalarChainFixture(t)
	if !Equal(ScalarBase(second), Text) || !Equal(second.DefinedBase(), first) {
		t.Fatal("base chain erased")
	}
	if !ExplicitConversion(first, second) || !ExplicitConversion(second, first) {
		t.Fatal("immediate conversion rejected")
	}
	if ExplicitConversion(second, Text) || ExplicitConversion(Text, second) {
		t.Fatal("implicit multi-layer conversion")
	}
}

func TestDefinedScalarChainOperators(t *testing.T) {
	_, second := scalarChainFixture(t)
	plus, err := Binary("+", second, second)
	if err != nil || !Equal(plus.Result, second) {
		t.Fatal("concatenation erased identity", err)
	}
	eq, err := Binary("==", second, second)
	if err != nil || !Equal(eq.Result, Bool) {
		t.Fatal("comparison result", err)
	}
}

func TestDefinedBoolConversion(t *testing.T) {
	flag := definedBoolFixture(t)
	for _, pair := range [][2]*Type{{flag, Bool}, {Bool, flag}, {Bool, Bool}} {
		if !ExplicitConversion(pair[0], pair[1]) {
			t.Fatal("Bool conversion rejected")
		}
	}
	if !ScalarConversionTarget(Bool) {
		t.Fatal("Bool target unavailable")
	}
	for _, from := range []*Type{I64, Text} {
		if ExplicitConversion(from, Bool) {
			t.Fatal("truthiness conversion admitted")
		}
	}
}
func TestDefinedBoolLogicalBoundary(t *testing.T) {
	flag := definedBoolFixture(t)
	if _, err := Binary("&&", flag, flag); err == nil {
		t.Fatal("nominal Bool accepted as condition")
	}
	if _, err := Unary("!", flag); err == nil {
		t.Fatal("nominal Bool negation without unwrapping")
	}
}
func definedBoolFixture(t *testing.T) *Type {
	t.Helper()
	flag, err := NewDefined("Flag", Bool)
	if err != nil {
		t.Fatal(err)
	}
	return flag
}

func scalarChainFixture(t *testing.T) (*Type, *Type) {
	t.Helper()
	first, err := NewDefined("Email", Text)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewDefined("Verified", first)
	if err != nil {
		t.Fatal(err)
	}
	return first, second
}
