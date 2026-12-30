package types

import (
	"fmt"
	"maps"
)

// Solver handles equality constraints only. Assignability, overload
// selection, generalization and flow-sensitive narrowing belong to the
// checker, not to unification. A failed Unify is transactional.
type Solver struct {
	bindings map[ID]*Type
	rigid    map[ID]bool
	unions   [][2]*Type // equality obligations local to one Unify trial
}

func (s *Solver) Unify(left, right *Type) error {
	if left.Kind() == Invalid || right.Kind() == Invalid {
		return fmt.Errorf("cannot unify invalid types")
	}
	trial := Solver{bindings: maps.Clone(s.bindings), rigid: s.rigid}
	if trial.bindings == nil {
		trial.bindings = make(map[ID]*Type)
	}
	if err := trial.unify(left, right); err != nil {
		return err
	}
	for _, pair := range trial.unions {
		a, b := trial.Resolve(pair[0]), trial.Resolve(pair[1])
		if !Equal(a, b) {
			return mismatch(a, b)
		}
	}
	s.bindings = trial.bindings
	return nil
}

func (s *Solver) unify(left, right *Type) error {
	left, right = s.Resolve(left), s.Resolve(right)
	if Equal(left, right) {
		return nil
	}
	if left.IsNatural() != right.IsNatural() {
		return mismatch(left, right)
	}
	if s.canBind(left) {
		return s.bind(left, right)
	}
	if s.canBind(right) {
		return s.bind(right, left)
	}
	return s.unifyStructure(left, right)
}

func (s *Solver) unifyStructure(left, right *Type) error {
	if left.Kind() == Quantified && right.Kind() == Quantified {
		return s.unifyQuantified(left, right)
	}
	if !sameShape(left, right) {
		return s.unmatched(left, right)
	}
	if err := s.unifyArguments(left.args, right.args); err != nil {
		return err
	}
	return s.unifyParameters(left.params, right.params)
}

// A union is unordered. Other positions (e.g. a parameter of fn(T)->T|None)
// may settle its variables. Compare after substitution, never pair members.
func (s *Solver) unmatched(left, right *Type) error {
	if left.Kind() == Union || right.Kind() == Union {
		s.unions = append(s.unions, [2]*Type{left, right})
		return nil
	}
	return mismatch(left, right)
}

func sameShape(left, right *Type) bool {
	switch left.Kind() {
	case Struct, Enum:
		return left.nominal != nil && right.nominal != nil && left.nominal.id == right.nominal.id && len(left.args) == len(right.args)
	case Array, HashMap, Option, Result, Tuple, Matrix, Tensor, Iterator, Stream, Function:
		return sameStructuralShape(left, right)
	default:
		return false
	}
}

func sameStructuralShape(left, right *Type) bool {
	if left.Kind() != right.Kind() || !sameTensorRank(left, right) {
		return false
	}
	return len(left.args) == len(right.args) && len(left.params) == len(right.params)
}

func mismatch(left, right *Type) error {
	return fmt.Errorf("cannot unify %s with %s", left, right)
}

func (s *Solver) unifyArguments(left, right []*Type) error {
	for i, arg := range left {
		if err := s.unify(arg, right[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s *Solver) unifyParameters(left, right []Parameter) error {
	for i, param := range left {
		if param.ByName != right[i].ByName {
			return fmt.Errorf("incompatible parameter evaluation modes")
		}
		if err := s.unify(param.Type, right[i].Type); err != nil {
			return err
		}
	}
	return nil
}

func (s *Solver) canBind(t *Type) bool {
	return t.Kind() == Variable && !s.IsRigid(t.ID())
}

func (s *Solver) bind(variable, value *Type) error {
	if occurs(variable.ID(), value) {
		return fmt.Errorf("recursive type: %s occurs in %s", variable, value)
	}
	s.bindings[variable.ID()] = value
	return nil
}

func occurs(id ID, value *Type) bool {
	if value.ID() == id {
		return true
	}
	if value.Kind() == Quantified {
		return FreeVariables(value)[id] != nil
	}
	return value.anyChild(func(child *Type) bool {
		return occurs(id, child)
	})
}

// Resolve recursively applies the current substitution and re-normalizes
// unions. Constructors were validated when created, so reconstruction cannot
// fail. Unbound variables remain distinct inference variables.
func (s *Solver) Resolve(t *Type) *Type {
	if t.Kind() == Invalid {
		return t
	}
	if replacement := s.bindings[t.ID()]; replacement != nil {
		return s.Resolve(replacement)
	}
	if t.Kind() == Quantified {
		return s.resolveQuantified(t)
	}
	if len(t.args) == 0 {
		return t
	}
	args := s.resolveArguments(t.args)
	switch t.Kind() {
	case Struct, Enum:
		return t.reapplyNominal(args)
	case Union:
		result, _ := Join(args...)
		return result
	case Function:
		result, _ := Callable(s.resolveParameters(t.params), args[0])
		return result
	default:
		return t.reapplyStructural(args)
	}
}

func (s *Solver) resolveArguments(args []*Type) []*Type {
	resolved := make([]*Type, len(args))
	for i, arg := range args {
		resolved[i] = s.Resolve(arg)
	}
	return resolved
}

func (s *Solver) resolveParameters(params []Parameter) []Parameter {
	resolved := make([]Parameter, len(params))
	for i, param := range params {
		resolved[i] = Parameter{Type: s.Resolve(param.Type), ByName: param.ByName}
	}
	return resolved
}

// NewRigidVariable declares a universally quantified type in a generic
// body. Inference may bind a fresh variable to it, but cannot specialize it.
func (s *Solver) NewRigidVariable(name string) *Type {
	return s.NewConstrainedRigidVariable(name, nil)
}

func (s *Solver) NewConstrainedRigidVariable(name string, constraint *Interface) *Type {
	v := FreshVariable()
	v.variableName = name
	v.constraint = constraint
	if s.rigid == nil {
		s.rigid = make(map[ID]bool)
	}
	s.rigid[v.ID()] = true
	return v
}

func (s *Solver) IsRigid(id ID) bool {
	return s.rigid[id]
}

// Bound variables are not affected by substitutions outside their quantifier.
func (s *Solver) resolveQuantified(t *Type) *Type {
	replacements := make(map[ID]*Type)
	for id, variable := range FreeVariables(t) {
		resolved := s.Resolve(variable)
		if !Equal(variable, resolved) {
			replacements[id] = resolved
		}
	}
	return Substitute(t, replacements)
}
