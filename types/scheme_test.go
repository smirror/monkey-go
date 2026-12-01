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
