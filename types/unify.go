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
	flexible map[ID]bool // nil for an unrestricted solver; scoped instances bind only these variables
}

func (s *Solver) Unify(left, right *Type) error {
	if left.Kind() == Invalid || right.Kind() == Invalid {
		return fmt.Errorf("cannot unify invalid types")
	}
	trial := Solver{bindings: maps.Clone(s.bindings), flexible: s.flexible}
	if trial.bindings == nil {
		trial.bindings = make(map[ID]*Type)
	}
	if err := trial.unify(left, right); err != nil {
		return err
	}
	s.bindings = trial.bindings
	return nil
}

func (s *Solver) unify(left, right *Type) error {
	left, right = s.Resolve(left), s.Resolve(right)
	if Equal(left, right) {
		return nil
	}
	if s.canBind(left) {
		return s.bind(left, right)
	}
	if s.canBind(right) {
		return s.bind(right, left)
	}
	if !sameShape(left, right) {
		return mismatch(left, right)
	}
	if err := s.unifyArguments(left.args, right.args); err != nil {
		return err
	}
	return s.unifyParameters(left.params, right.params)
}

// A union is unordered; pairing sorted members containing variables is
// unsound. Until union-specific constraint solving is implemented, only
// identical resolved unions unify (or bind a whole type variable).
func sameShape(left, right *Type) bool {
	switch left.Kind() {
	case Array, HashMap, Option, Result, Tuple, Ref, Function:
		return left.Kind() == right.Kind() && len(left.args) == len(right.args) &&
			len(left.params) == len(right.params)
	default:
		return false
	}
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
	if len(t.args) == 0 {
		return t
	}
	args := s.resolveArguments(t.args)
	switch t.Kind() {
	case Union:
		result, _ := Join(args...)
		return result
	case Function:
		result, _ := Callable(s.resolveParameters(t.params), args[0])
		return result
	default:
		result, _ := Apply(t.Kind(), args...)
		return result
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


func (s *Solver) canBind(t *Type) bool {
	return t.Kind() == Variable && (s.flexible == nil || s.flexible[t.ID()])
}

// HasUnresolved reports whether a resolved type still contains an unbound
// flexible variable. Rigid variables from an enclosing quantified function
// are legitimate abstract types, not missing constraints.
func (s *Solver) HasUnresolved(t *Type) bool {
	return s.hasUnresolved(s.Resolve(t))
}

func (s *Solver) hasUnresolved(t *Type) bool {
	if t.Kind() == Invalid || s.canBind(t) {
		return true
	}
	return t.anyChild(func(child *Type) bool {
		return s.hasUnresolved(child)
	})
}
