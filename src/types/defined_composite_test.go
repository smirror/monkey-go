package types

import "testing"

func TestDefinedCompositeConversions(t *testing.T) {
	array, _ := Apply(Array, I64)
	defined, err := NewDefined("Scores", array)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]*Type{{array, defined}, {defined, array}, {defined, defined}} {
		if !ExplicitConversion(pair[0], pair[1]) {
			t.Fatal("rejected valid conversion")
		}
	}
	if ExplicitConversion(array, array) || Assignable(array, defined) || Assignable(defined, array) {
		t.Fatal("implicit aggregate conversion")
	}
}

func TestDefinedCompositeCapabilities(t *testing.T) {
	array, _ := Apply(Array, I64)
	defined, err := NewDefined("Scores", array)
	if err != nil {
		t.Fatal(err)
	}
	if DefinedHashable(defined) {
		t.Fatal("aggregate became hashable")
	}
	if !ConversionTarget(array) || ScalarConversionTarget(defined) {
		t.Fatal("invalid composite capability")
	}
	op, err := Binary("==", defined, defined)
	if err != nil || !Equal(op.Result, Bool) {
		t.Fatal("equality", err)
	}
}
func TestDefinedTaggedAndUnionBases(t *testing.T) {
	option, _ := Apply(Option, I64)
	defined, _ := NewDefined("Maybe", option)
	if !ExplicitConversion(NoneType, defined) {
		t.Fatal("None widening rejected")
	}
	union, _ := Join(Text, I64)
	wrapped, _ := NewDefined("Value", union)
	if !ExplicitConversion(Text, wrapped) || !ExplicitConversion(I64, wrapped) {
		t.Fatal("union wrapping")
	}
	if DefinedHashable(wrapped) || ExplicitConversion(wrapped, Text) {
		t.Fatal("union payload escaped")
	}
}
func TestDefinedBaseBoundaries(t *testing.T) {
	module, _ := NewModuleNamespaceWithTypes("lib", nil, nil)
	for _, typ := range []*Type{nil, FreshVariable(), UnitType, NoneType, NeverType, module} {
		if _, err := NewDefined("Invalid", typ); err == nil {
			t.Fatal("invalid base admitted", typ)
		}
	}
}
