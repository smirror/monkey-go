package types

import "maps"

// Compare nested forall bodies under the same fresh rigid parameters.
// Only outer variables may be solved, and no local binder can escape.
func (s *Solver) unifyQuantified(left, right *Type) error {
	if len(left.bound) != len(right.bound) || left.ownerArity != right.ownerArity {
		return mismatch(left, right)
	}
	outer := s.rigid
	s.rigid = maps.Clone(outer)
	defer func() { s.rigid = outer }()
	a, b := make(map[ID]*Type), make(map[ID]*Type)
	inner := make(map[ID]bool)
	for i, x := range left.bound {
		y := right.bound[i]
		if x.IsNatural() != y.IsNatural() || !sameBound(x.constraint, y.constraint) {
			return mismatch(left, right)
		}
		v := s.NewConstrainedRigidVariable(x.VariableName(), x.constraint)
		v.naturalVariable = x.naturalVariable
		a[x.ID()], b[y.ID()] = v, v
		inner[v.ID()] = true
	}
	if err := s.unify(Substitute(left.args[0], a), Substitute(right.args[0], b)); err != nil {
		return err
	}
	if s.escapingBinder(inner) {
		return mismatch(left, right)
	}
	return nil
}

func (s *Solver) escapingBinder(inner map[ID]bool) bool {
	for _, t := range s.bindings {
		for id := range FreeVariables(t) {
			if inner[id] {
				return true
			}
		}
	}
	return false
}

func sameBound(x, y *Interface) bool {
	if x == nil || y == nil {
		return x == y
	}
	return x.ID() == y.ID()
}
