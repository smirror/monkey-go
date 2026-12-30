package types

import "testing"

func TestDefinedNumericIdentity(t *testing.T) {
	a, err := NewDefined("UserId", I64)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewDefined("UserId", I64)
	if Equal(a, b) || Equal(a, I64) || Assignable(a, I64) || Assignable(I64, a) || Assignable(a, b) {
		t.Fatal("lost nominal identity")
	}
	if !Concrete(a) || a.NominalIdentity() != a.ID() || !Equal(a.DefinedBase(), I64) {
		t.Fatal("invalid descriptor")
	}
	for _, op := range []string{"+", "-", "*", "/", "%"} {
		v, err := Binary(op, a, a)
		if err != nil || !Equal(v.Result, a) {
			t.Fatalf("%s: %+v %v", op, v, err)
		}
	}
	for _, op := range []string{"==", "!=", "<", ">="} {
		v, err := Binary(op, a, a)
		if err != nil || !Equal(v.Result, Bool) {
			t.Fatalf("%s: %+v %v", op, v, err)
		}
		if _, err := Binary(op, a, b); err == nil {
			t.Fatal("cross nominal comparison")
		}
	}
	if !ExplicitConversion(I64, a) || !ExplicitConversion(a, I64) || ExplicitConversion(a, b) || ExplicitConversion(a, U64) {
		t.Fatal("wrong conversion rule")
	}
	var solver Solver
	if err := solver.Unify(a, b); err == nil {
		t.Fatal("unified independent types")
	}
	if _, err := NewDefined("Unsupported", UnitType); err == nil {
		t.Fatal("admitted unsupported base")
	}
}
