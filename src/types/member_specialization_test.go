package types

import "testing"

func TestOwnerSpecialization(t *testing.T) {
	x, u := FreshVariable(), FreshVariable()
	family, _ := NewGenericStruct("Box", []*Type{x}, []Field{{Name: "x", Type: x}})
	number, _ := family.Apply(I64)
	text, _ := family.Apply(Text)
	fn, _ := Callable([]Parameter{{Type: u}}, u)
	if _, err := Quantify([]*Type{x, u}, fn); err == nil {
		t.Fatal("unused local binder")
	}
	if _, err := QuantifyMember([]*Type{u}, fn, 2); err == nil {
		t.Fatal("invalid inherited count")
	}
	poly, err := QuantifyMember([]*Type{x, u}, fn, 1)
	if err != nil || !poly.RequiresOwner() {
		t.Fatal(err)
	}
	partial, _ := Quantify([]*Type{u}, fn)
	instance, _ := Callable([]Parameter{{Type: Bool}}, Bool)
	checkOwnerCalls(t, poly, number, text, partial, instance)
	if _, err := BindMemberSpecialization(partial, partial, text); err == nil {
		t.Fatal("wrong residual arity")
	}
	badBody, _ := Callable([]Parameter{{Type: u}}, Text)
	bad, _ := Quantify([]*Type{u}, badBody)
	if _, err := BindMemberSpecialization(poly, bad, text); err == nil {
		t.Fatal("wrong residual body")
	}
}

func checkOwnerCalls(t *testing.T, poly, number, text *Type, signatures ...*Type) {
	t.Helper()
	x := poly.BoundVariables()[0]
	for _, typ := range signatures {
		sub, err := BindMemberSpecialization(poly, typ, number)
		if err != nil || !Equal(sub[x.ID()], I64) {
			t.Fatal(sub, err)
		}
		if _, err := BindSpecialization(poly, typ); err == nil {
			t.Fatal("missing receiver")
		}
		if SpecializationKey(typ, number) == SpecializationKey(typ, text) {
			t.Fatal("owner omitted from cache key")
		}
		if SpecializationKey(typ, nil) != typ.ID() {
			t.Fatal("ordinary cache changed")
		}
	}

}

func TestOwnerConstantExports(t *testing.T) {
	x := FreshVariable()
	family, _ := NewGenericStruct("Box", []*Type{x}, []Field{{Name: "x", Type: x}})
	number, _ := family.Apply(I64)
	body, _ := Apply(Array, x)
	aliasTarget, _ := family.Apply(x)
	alias, _ := NewAliasTemplate([]*Type{x}, aliasTarget)
	for _, owner := range []ExportedType{{Closed: number}, {Generic: family}, {Alias: alias}} {
		members := ModuleMembers{Associated: []ModuleAssociated{{Owner: family.ID(), Name: "Empty", Type: body}, {Owner: family.ID(), Name: "N", Type: I64}}}
		exports := map[string]ExportedType{"Owner": owner}
		if _, err := NewModuleNamespaceWithMembers("lib", nil, exports, members); err != nil {
			t.Fatal(err)
		}
		members.Associated[0].Type = FreshVariable()
		if _, err := NewModuleNamespaceWithMembers("lib", nil, exports, members); err == nil {
			t.Fatal("unbound constant")
		}
	}
	expect, _ := Apply(Array, I64)
	if !Equal(number.SpecializeConstant(body), expect) {
		t.Fatal("wrong constant application")
	}
	if I64.SpecializeConstant(body) != nil {
		t.Fatal("non-family receiver")
	}
	open, _ := Callable(nil, x)
	if number.SpecializeConstant(open) != nil {
		t.Fatal("open function admitted as constant")
	}
}

func TestNestedQuantifiersDoNotLeak(t *testing.T) {
	poly := func(param, result *Type) *Type {
		body, _ := Callable([]Parameter{{Type: param}}, result)
		out, err := Quantify([]*Type{param}, body)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	var s Solver
	a, b, outer := FreshVariable(), FreshVariable(), FreshVariable()
	if err := s.Unify(poly(a, outer), poly(b, b)); err == nil {
		t.Fatal("local binder escaped")
	}
	if !Equal(s.Resolve(outer), outer) {
		t.Fatal("failed unification changed solver")
	}
	if err := s.Unify(poly(a, outer), poly(b, I64)); err != nil {
		t.Fatal(err)
	}
	if !Equal(s.Resolve(outer), I64) {
		t.Fatal("outer binder not inferred")
	}
	boundSig, _ := Callable(nil, Bool)
	contract, _ := NewInterface("P", []Requirement{{Name: "ok", Signature: boundSig}})
	c := s.NewConstrainedRigidVariable("C", contract)
	if err := s.Unify(poly(a, I64), poly(c, I64)); err == nil {
		t.Fatal("constraint lost")
	}
	d := s.NewConstrainedRigidVariable("D", contract)
	if err := s.Unify(poly(c, FreshVariable()), poly(d, Bool)); err != nil {
		t.Fatal(err)
	}
}
