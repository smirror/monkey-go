package types

import "fmt"

// BindSpecialization recovers the template's own binder IDs from a
// checked concrete callable signature. Never infer from runtime values;
// the caller's type includes information absent from empty/tagged values.
func BindSpecialization(poly, instance *Type) (map[ID]*Type, error) {
	return BindMemberSpecialization(poly, instance, nil)
}

func BindMemberSpecialization(poly, instance, owner *Type) (map[ID]*Type, error) {
	if !WithinExpansionBudget(instance, nil) {
		return nil, fmt.Errorf("generic specialization exceeds size or depth limit")
	}
	if instance.Kind() == Quantified {
		return bindPartialOwner(poly, instance, owner)
	}
	if poly.Kind() != Quantified || !concreteCallable(instance) {
		return nil, fmt.Errorf("generic call requires a checked concrete instantiation")
	}
	body := poly.args[0]
	var solver Solver
	if err := solver.bindOwner(poly, owner); err != nil {
		return nil, err
	}
	if err := solver.Unify(body, instance); err != nil {
		return nil, fmt.Errorf("generic signature specialization: %w", err)
	}
	return solver.checkedArguments(poly, instance)
}

func concreteCallable(t *Type) bool {
	return t.Kind() == Function && Concrete(t)
}

func (solver *Solver) checkedArguments(poly, instance *Type) (map[ID]*Type, error) {
	replacements := make(map[ID]*Type, len(poly.bound))
	for _, v := range poly.bound {
		t := solver.Resolve(v)
		if !Concrete(t) {
			return nil, fmt.Errorf("unresolved generic type argument")
		}
		replacements[v.ID()] = t
	}
	if !Equal(Substitute(poly.args[0], replacements), instance) {
		return nil, fmt.Errorf("generic specialization does not reproduce checked signature")
	}
	return replacements, nil
}

func concreteFamily(owner *Type) bool { return Concrete(owner) && owner.nominal != nil }

func (s *Solver) bindOwner(poly, owner *Type) error {
	if !poly.RequiresOwner() {
		return nil
	}
	if !concreteFamily(owner) || len(owner.args) != poly.ownerArity {
		return fmt.Errorf("associated function requires explicit owner type arguments")
	}
	for i, arg := range owner.args {
		if err := s.Unify(poly.bound[i], arg); err != nil {
			return err
		}
	}
	return nil
}

// The same callable signature can select different generic owner bodies.
func SpecializationKey(instance, owner *Type) ID {
	if owner == nil {
		return instance.ID()
	}
	return ID(fmt.Sprintf("%d:%s%s", len(owner.ID()), owner.ID(), instance.ID()))
}

// A first-class member can retain its own binders after the owner is fixed.
func bindPartialOwner(poly, instance, owner *Type) (map[ID]*Type, error) {
	if !concreteFamily(owner) || poly.Kind() != Quantified {
		return nil, fmt.Errorf("invalid generic member owner")
	}
	n := len(owner.args)
	if n != len(poly.bound)-len(instance.bound) {
		return nil, fmt.Errorf("invalid generic member arity")
	}
	sub := make(map[ID]*Type, n)
	for i, p := range poly.bound[:n] {
		sub[p.ID()] = owner.args[i]
	}
	remaining, err := Quantify(poly.bound[n:], Substitute(poly.args[0], sub))
	if err != nil || !Equal(remaining, instance) {
		return nil, fmt.Errorf("generic member specialization does not reproduce checked signature")
	}
	return sub, nil
}
