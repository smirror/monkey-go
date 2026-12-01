package types

import "testing"

func TestFunctionSchemeInstantiationIsolation(t *testing.T) {
	v := FreshVariable()
	array, _ := Apply(Array, v)
	body, _ := Callable([]Parameter{{Type: v}}, array)
	scheme, err := QuantifyFunction(body)
	if err != nil {
		t.Fatal(err)
	}
	if got := scheme.String(); got != "forall T1. fn(T1) -> Array[T1]" {
		t.Fatal(got)
	}
	first, second := scheme.Instantiate(), scheme.Instantiate()
	if Equal(first.Parameters()[0].Type, second.Parameters()[0].Type) {
		t.Fatal("separate instantiations reused a variable")
	}
	var solver Solver
	if err := solver.Unify(first.Parameters()[0].Type, I64); err != nil {
		t.Fatal(err)
	}
	if got := SourceString(solver.Resolve(first)); got != "fn(i64) -> Array[i64]" {
		t.Fatal(got)
	}
	if Concrete(solver.Resolve(second)) || Concrete(scheme.Body()) {
		t.Fatal("one instantiation specialized another")
	}
}

func TestFunctionSchemeRejectsResultOnlyVariable(t *testing.T) {
	body, _ := Callable([]Parameter{{Type: I64}}, FreshVariable())
	if _, err := QuantifyFunction(body); err == nil {
		t.Fatal("result-only variable accepted")
	}
}


func TestScopedInstantiationDoesNotSpecializeCaller(t *testing.T) {
	v := FreshVariable()
	body, _ := Callable([]Parameter{{Type: v}}, v)
	scheme, err := QuantifyFunction(body)
	if err != nil {
		t.Fatal(err)
	}
	instance, solver := scheme.InstantiateScoped()
	rigid := FreshVariable()
	if !solver.HasUnresolved(instance) {
		t.Fatal("fresh scheme variable was not reported")
	}
	flexible := instance.Parameters()[0].Type
	if err := solver.Unify(flexible, rigid); err != nil {
		t.Fatal(err)
	}
	if solver.HasUnresolved(instance) {
		t.Fatal("rigid caller type was mistaken for an unsolved callee")
	}
	if err := solver.Unify(flexible, I64); err == nil {
		t.Fatal("callee specialized a rigid caller variable")
	}
	if !Equal(solver.Resolve(flexible), rigid) || !Equal(solver.Resolve(rigid), rigid) {
		t.Fatal("failed unification modified the rigid caller")
	}
	option, _ := Apply(Option, rigid)
	if !AssignableRigid(NoneType, option) || AssignableRigid(I64, rigid) {
		t.Fatal("abstract assignability is not conservative")
	}
	union, _ := Join(rigid, Text)
	if !AssignableRigid(rigid, union) || !AssignableRigid(Text, union) {
		t.Fatal("abstract union membership failed")
	}
}
