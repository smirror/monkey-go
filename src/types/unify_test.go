package types

import "testing"

func TestUnificationOfNestedFunctionAndCollections(t *testing.T) {
	x, y := FreshVariable(), FreshVariable()
	var solver Solver
	left := callable(t, []Parameter{{Type: applied(t, Array, x), ByName: true}}, applied(t, Result, y, Text))
	right := callable(t, []Parameter{{Type: applied(t, Array, I64), ByName: true}}, applied(t, Result, Bool, Text))
	if err := solver.Unify(left, right); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(left), right) {
		t.Fatal("nested constraints not resolved")
	}
	if !Equal(solver.Resolve(x), I64) || !Equal(solver.Resolve(y), Bool) {
		t.Fatal("wrong substitutions")
	}
}

func TestUnificationRejectsInfiniteTypesAndRollsBack(t *testing.T) {
	x, y := FreshVariable(), FreshVariable()
	var solver Solver
	if err := solver.Unify(x, applied(t, Array, x)); err == nil {
		t.Fatal("occurs check failed")
	}
	if err := solver.Unify(applied(t, Tuple, x, Text), applied(t, Tuple, I64, Bool)); err == nil {
		t.Fatal("incompatible tuple accepted")
	}
	if !Equal(solver.Resolve(x), x) {
		t.Fatal("failed constraint leaked a binding")
	}
	if err := solver.Unify(x, y); err != nil {
		t.Fatal(err)
	}
	if err := solver.Unify(y, applied(t, Option, x)); err == nil {
		t.Fatal("indirect recursive constraint accepted")
	}
}

func TestUnionUnificationIsConservative(t *testing.T) {
	x := FreshVariable()
	var solver Solver
	union := joined(t, x, Text)
	if err := solver.Unify(union, joined(t, I64, Text)); err == nil {
		t.Fatal("unordered union variables were paired arbitrarily")
	}
	if err := solver.Unify(x, Text); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(union), Text) {
		t.Fatal("substitution did not normalize union")
	}
}

func TestFunctionEvaluationModeMismatch(t *testing.T) {
	var solver Solver
	a := callable(t, []Parameter{{Type: I64}}, Text)
	b := callable(t, []Parameter{{Type: I64, ByName: true}}, Text)
	if err := solver.Unify(a, b); err == nil {
		t.Fatal("incompatible callable types accepted")
	}
}
func TestUnionConstraintsUseIndependentParameterEvidence(t *testing.T) {
	for _, result := range []*Type{I64, Text} {
		x := FreshVariable()
		var solver Solver
		template := callable(t, []Parameter{{Type: applied(t, Array, x)}}, joined(t, x, I64))
		concrete := callable(t, []Parameter{{Type: applied(t, Array, result)}}, joined(t, result, I64))
		if err := solver.Unify(template, concrete); err != nil {
			t.Fatal(err)
		}
		if !Equal(solver.Resolve(template), concrete) {
			t.Fatal("failed to resolve function")
		}
	}
}

func TestUnionConstraintFailureRollsBack(t *testing.T) {
	var solver Solver
	x := FreshVariable()
	left := applied(t, Tuple, joined(t, x, NoneType), x)
	right := applied(t, Tuple, joined(t, Text, NoneType), Bool)
	if solver.Unify(left, right) == nil {
		t.Fatal("different unions accepted")
	}
	if !Equal(solver.Resolve(x), x) {
		t.Fatal("leaked failed binding")
	}
}
