package types

import "maps"

// A quantified callable is an ordinary function value at runtime. Bound
// parameters need not be concrete, but unsupported explicit widths and
// unresolved free variables are not available runtime descriptors.
func availableQuantified(t *Type, bound map[ID]bool) bool {
	switch t.Kind() {
	case Invalid:
		return false
	case Variable:
		return bound[t.ID()]
	case Integer, Float:
		return RuntimeNumeric(t)
	case Quantified:
		bound = withBoundVariables(bound, t.bound)
	}
	return !t.anyChild(func(child *Type) bool {
		return !availableQuantified(child, bound)
	})
}

func withBoundVariables(bound map[ID]bool, variables []*Type) map[ID]bool {
	local := maps.Clone(bound)
	if local == nil {
		local = make(map[ID]bool)
	}
	for _, variable := range variables {
		local[variable.ID()] = true
	}
	return local
}
