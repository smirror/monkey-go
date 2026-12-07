package types

import "testing"

func TestInvalidDescriptorsReportErrors(t *testing.T) {
	if _, err := Numeric(Boolean, 64, true); err == nil {
		t.Fatal("nonnumeric kind accepted")
	}
	if _, err := Callable(nil, nil); err == nil {
		t.Fatal("missing result type accepted")
	}
	if _, err := Callable([]Parameter{{Type: nil}}, I64); err == nil {
		t.Fatal("missing parameter type accepted")
	}
}

func TestInvalidTypeDisplay(t *testing.T) {
	var invalid *Type
	if invalid.ID() != "" || invalid.String() != "<invalid>" {
		t.Fatal("invalid descriptor has a usable identity")
	}
	var s Solver
	if s.Resolve(invalid) != nil {
		t.Fatal("invalid descriptor resolved into a type")
	}
	if err := s.Unify(invalid, I64); err == nil {
		t.Fatal("invalid descriptor unified")
	}
}

func TestUnionWideningAndNestedVariables(t *testing.T) {
	narrow := joined(t, Text, I64)
	wide := joined(t, Bool, Text, I64)
	if !Assignable(narrow, wide) {
		t.Fatal("union widening rejected")
	}
	fn := callable(t, []Parameter{{Type: FreshVariable()}}, I64)
	if Concrete(fn) {
		t.Fatal("function parameter contains an unresolved variable")
	}
}

func TestUnifyRightVariableAndParameterFailure(t *testing.T) {
	var solver Solver
	x, y := FreshVariable(), FreshVariable()
	if err := solver.Unify(I64, x); err != nil {
		t.Fatal(err)
	}
	a := callable(t, []Parameter{{Type: Bool}}, y)
	b := callable(t, []Parameter{{Type: I64}}, Text)
	if err := solver.Unify(a, b); err == nil {
		t.Fatal("incompatible parameter accepted")
	}
	if !Equal(solver.Resolve(y), y) || !Equal(solver.Resolve(x), I64) {
		t.Fatal("failed constraint disturbed existing solver state")
	}
}

func TestOccursCheckInFunctionParameters(t *testing.T) {
	x := FreshVariable()
	fn := callable(t, []Parameter{{Type: x}}, UnitType)
	var solver Solver
	if err := solver.Unify(x, fn); err == nil {
		t.Fatal("infinite function type accepted")
	}
}

func TestOperatorAvailabilityAndNever(t *testing.T) {
	f16, _ := Numeric(Float, 16, false)
	fn := callable(t, []Parameter{{Type: f16}}, UnitType)
	if _, err := Binary("==", fn, fn); err == nil {
		t.Fatal("unsupported parameter width accepted")
	}
	noReturn := callable(t, nil, NeverType)
	if _, err := Binary("==", noReturn, noReturn); err != nil {
		t.Fatal("Never return type is not a runtime Never operand")
	}
	if _, err := Binary("==", NeverType, I64); err == nil {
		t.Fatal("Never accepted as a runtime value")
	}
}

func TestUnaryNumericAndUnresolvedConversion(t *testing.T) {
	op, err := Unary("-", F64)
	if err != nil || !Equal(op.Result, F64) {
		t.Fatal("float negation did not preserve type")
	}
	if ExplicitConversion(FreshVariable(), Text) {
		t.Fatal("unresolved variable is not convertible")
	}
}
