package types

import (
	"fmt"
	"slices"
	"strings"
)

// Callable constructs a function type. The sole argument in Type.Arguments
// is its result type; Parameters carries argument types and evaluation modes.
func Callable(params []Parameter, result *Type) (*Type, error) {
	if result.Kind() == Invalid || result.IsNatural() {
		return nil, fmt.Errorf("invalid function result")
	}
	names := make([]string, len(params))
	for i, param := range params {
		if param.Type.Kind() == Invalid || param.Type.IsNatural() {
			return nil, fmt.Errorf("invalid parameter %d", i)
		}
		names[i] = param.Type.String()
		if param.ByName {
			names[i] = "lazy " + names[i]
		}
	}
	id := ID("fn(" + strings.Join(names, ",") + ")->" + result.String())
	return &Type{kind: Function, id: id, params: slices.Clone(params), args: []*Type{result}}, nil
}

// Join flattens, deduplicates, sorts and removes Never. Empty unions are
// Never; singleton unions collapse. Option and None are not implicitly
// unwrapped. This is normalization, not general subtyping.
func Join(members ...*Type) (*Type, error) {
	if !validTypes(members) {
		return nil, fmt.Errorf("invalid union member")
	}
	unique := make(map[ID]*Type)
	for _, member := range members {
		collectMembers(unique, member)
	}
	return normalizedUnion(unique), nil
}

func collectMembers(unique map[ID]*Type, member *Type) {
	switch member.Kind() {
	case Never:
	case Union:
		for _, child := range member.args {
			collectMembers(unique, child)
		}
	default:
		unique[member.ID()] = member
	}
}

func normalizedUnion(unique map[ID]*Type) *Type {
	members := make([]*Type, 0, len(unique))
	for _, member := range unique {
		members = append(members, member)
	}
	slices.SortFunc(members, func(a, b *Type) int {
		return strings.Compare(a.String(), b.String())
	})
	switch len(members) {
	case 0:
		return NeverType
	case 1:
		return members[0]
	default:
		return &Type{kind: Union, id: ID("Union<" + typeList(members) + ">"), args: members}
	}
}

// Concrete distinguishes resolved types from inference placeholders. This
// deliberately does not use Any or an error type to conceal unresolved terms.
func Concrete(t *Type) bool {
	switch t.Kind() {
	case Invalid, Variable:
		return false
	case Quantified:
		return len(FreeVariables(t)) == 0
	}
	return !t.anyChild(func(child *Type) bool {
		return !Concrete(child)
	})
}

// Assignable is intentionally conservative. Mutable composites are
// invariant; no implicit numeric conversion is performed on assignment.
// Union membership and immutable Option/Result payload widening are supported.
func Assignable(from, to *Type) bool {
	if !Concrete(from) || !Concrete(to) {
		return false
	}
	return assignConcrete(from, to)
}

// AssignableAbstract applies conservative structural widening to types that
// may contain variables, treating their identities as opaque (not solving).
// Inference and explicit variable rigidity remain the solver's responsibility.
func AssignableAbstract(from, to *Type) bool {
	if from.Kind() == Invalid || to.Kind() == Invalid {
		return false
	}
	return assignConcrete(from, to)
}

func assignConcrete(from, to *Type) bool {
	if Equal(from, to) || from.Kind() == Never {
		return true
	}
	if from.Kind() == Union {
		return !slices.ContainsFunc(from.args, func(member *Type) bool {
			return !assignConcrete(member, to)
		})
	}
	if to.Kind() == Union {
		return slices.ContainsFunc(to.args, func(member *Type) bool {
			return assignConcrete(from, member)
		})
	}
	if from.Kind() == None && to.Kind() == Option {
		return true
	}
	return assignTaggedPayloads(from, to)
}

// Option and Result are immutable tagged values; widening their payload
// descriptors is safe. Array/HashMap remain invariant.
func assignTaggedPayloads(from, to *Type) bool {
	if from.Kind() != to.Kind() {
		return false
	}
	switch from.Kind() {
	case Option, Result:
		for i, arg := range from.args {
			if !assignConcrete(arg, to.args[i]) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
