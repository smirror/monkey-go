package types

import "testing"

func TestRigidVariableIdentity(t *testing.T) {
	var solver Solver
	rigid := solver.NewRigidVariable("T")
	if rigid.VariableName() != "T" {
		t.Fatal("missing source type parameter name")
	}
	if !solver.IsRigid(rigid.ID()) {
		t.Fatal("missing rigid variable identity")
	}
	if I64.VariableName() != "" {
		t.Fatal("primitive has a type variable name")
	}
	if solver.IsRigid(FreshVariable().ID()) {
		t.Fatal("ordinary inference variable is rigid")
	}
	other := solver.NewRigidVariable("T")
	if Equal(rigid, other) {
		t.Fatal("same name reused type variable identity")
	}
	if err := solver.Unify(rigid, other); err == nil {
		t.Fatal("different rigid variables unified")
	}
}

func TestRigidVariableCannotBeSpecializedThroughAlias(t *testing.T) {
	var solver Solver
	rigid := solver.NewRigidVariable("T")
	flexible := FreshVariable()
	if err := solver.Unify(flexible, rigid); err != nil {
		t.Fatal(err)
	}
	if err := solver.Unify(flexible, I64); err == nil {
		t.Fatal("rigid variable was specialized through alias")
	}
	if !Equal(solver.Resolve(flexible), rigid) {
		t.Fatal("failed unification mutated the alias")
	}
}

func TestRigidVariableUnificationInEitherOperand(t *testing.T) {
	var solver Solver
	rigid := solver.NewRigidVariable("T")
	flexible := FreshVariable()
	if err := solver.Unify(rigid, flexible); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(flexible), rigid) {
		t.Fatal("flexible variable did not resolve")
	}
	if err := solver.Unify(rigid, Text); err == nil {
		t.Fatal("rigid variable was specialized")
	}
}

func TestAbstractAssignability(t *testing.T) {
	var solver Solver
	v := solver.NewRigidVariable("T")
	union, _ := Join(v, NoneType)
	option, _ := Apply(Option, v)
	for _, tc := range []struct {
		from, to *Type
		want     bool
	}{
		{v, v, true},
		{v, union, true},
		{NoneType, union, true},
		{I64, union, false},
		{I64, v, false},
		{NoneType, option, true},
		{NeverType, v, true},
		{nil, v, false},
		{v, nil, false},
	} {
		if got := AssignableAbstract(tc.from, tc.to); got != tc.want {
			t.Errorf("assign %v to %v: %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
