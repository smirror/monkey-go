package types

import "testing"

func TestRigidTypeParameterCannotBeSpecialized(t *testing.T) {
	var solver Solver
	rigid := solver.NewRigidVariable("T")
	flexible := FreshVariable()
	if rigid.VariableName() != "T" || !solver.IsRigid(rigid.ID()) {
		t.Fatal("missing rigid type identity")
	}
	if err := solver.Unify(flexible, rigid); err != nil {
		t.Fatal(err)
	}
	if err := solver.Unify(flexible, I64); err == nil {
		t.Fatal("a rigid variable was specialized through an alias")
	}
	if !Equal(solver.Resolve(flexible), rigid) {
		t.Fatal("failed unification modified the rigid variable")
	}
	other := solver.NewRigidVariable("T")
	if err := solver.Unify(rigid, other); err == nil {
		t.Fatal("same-spelled type parameters shared an identity")
	}
	union, _ := Join(rigid, NoneType)
	if !AssignableAbstract(rigid, union) || AssignableAbstract(I64, union) {
		t.Fatal("abstract union assignment was unsound")
	}
}
