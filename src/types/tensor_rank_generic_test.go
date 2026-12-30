package types

import "testing"

func TestFixedTensorSubstitution(t *testing.T) {
	v := FreshVariable()
	abstract := fixedRank(t, v, 3)
	concrete := fixedRank(t, I64, 3)
	if !Equal(Substitute(abstract, map[ID]*Type{v.ID(): I64}), concrete) {
		t.Fatal("substitution erased rank")
	}
	if len(joined(t, concrete, fixedRank(t, I64, 4)).Arguments()) != 2 {
		t.Fatal("union collapsed different ranks")
	}
}

func TestFixedTensorUnificationRejectsRankMismatch(t *testing.T) {
	v := FreshVariable()
	abstract := fixedRank(t, v, 3)
	for _, wrong := range []*Type{fixedRank(t, I64, 4), applied(t, Tensor, I64)} {
		var solver Solver
		if err := solver.Unify(abstract, wrong); err == nil {
			t.Fatalf("unification erased rank: %v", wrong)
		}
		if !Equal(solver.Resolve(v), v) {
			t.Fatal("failed unification changed bindings")
		}
	}
}

func TestFixedTensorUnificationPreservesRank(t *testing.T) {
	v := FreshVariable()
	abstract := fixedRank(t, v, 3)
	concrete := fixedRank(t, I64, 3)
	var solver Solver
	if err := solver.Unify(abstract, concrete); err != nil {
		t.Fatal(err)
	}
	if !Equal(solver.Resolve(abstract), concrete) {
		t.Fatal("solver reconstruction erased rank")
	}
	nested := applied(t, Option, abstract)
	if !Equal(solver.Resolve(nested), applied(t, Option, concrete)) {
		t.Fatal("nested rank lost")
	}
}

func TestFixedTensorQuantifiedIdentity(t *testing.T) {
	makePoly := func(rank int) *Type {
		v := FreshVariable()
		inner := fixedRank(t, v, rank)
		fn := callable(t, []Parameter{{Type: inner}}, inner)
		poly, err := Quantify([]*Type{v}, fn)
		if err != nil {
			t.Fatal(err)
		}
		return poly
	}
	a, b, c := makePoly(3), makePoly(3), makePoly(4)
	if !Equal(a, b) || Equal(a, c) {
		t.Fatal("alpha canonical identity does not preserve rank")
	}
	instance := callable(t, []Parameter{{Type: fixedRank(t, I64, 3)}}, fixedRank(t, I64, 3))
	if _, err := BindSpecialization(a, instance); err != nil {
		t.Fatal(err)
	}
	if _, err := BindSpecialization(c, instance); err == nil {
		t.Fatal("specialization accepted wrong rank")
	}
}
