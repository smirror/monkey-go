package types

import "maps"

// Instantiate replaces only the outer quantified variables with fresh
// inference variables. Inner quantified parameters remain universally bound.
func Instantiate(t *Type) *Type {
	body, _ := InstantiateWithBindings(t)
	return body
}

// InstantiateWithBindings lets the checker retain obligations for every
// fresh constrained argument, including variables nested in a signature.
func InstantiateWithBindings(t *Type) (*Type, map[ID]*Type) {
	if t.Kind() != Quantified {
		return t, nil
	}
	replacements := make(map[ID]*Type, len(t.bound))
	for _, variable := range t.bound {
		fresh := FreshArgument(variable)
		fresh.constraint = variable.constraint
		replacements[variable.ID()] = fresh
	}
	return Substitute(t.args[0], replacements), replacements
}

// Substitute is simultaneous and capture avoiding. It is independent of
// Solver equality constraints and never mutates a type descriptor.
func Substitute(t *Type, replacements map[ID]*Type) *Type {
	switch t.Kind() {
	case Invalid:
		return t
	case Variable:
		if replacement := replacements[t.ID()]; replacement != nil {
			return replacement
		}
		return t
	case Quantified:
		return substituteQuantified(t, replacements)
	}
	return substituteStructure(t, replacements)
}

func substituteStructure(t *Type, replacements map[ID]*Type) *Type {
	if len(t.args) == 0 {
		return t
	}
	args := make([]*Type, len(t.args))
	for i, arg := range t.args {
		args[i] = Substitute(arg, replacements)
	}
	switch t.Kind() {
	case Struct, Enum:
		return t.reapplyNominal(args)
	case Union:
		joined, _ := Join(args...)
		return joined
	case Function:
		return substituteCallable(t, args[0], replacements)
	default:
		return t.reapplyStructural(args)
	}
}

func substituteCallable(t, result *Type, replacements map[ID]*Type) *Type {
	params := t.Parameters()
	for i, param := range params {
		params[i].Type = Substitute(param.Type, replacements)
	}
	fn, _ := Callable(params, result)
	return fn
}

func substituteQuantified(t *Type, replacements map[ID]*Type) *Type {
	local := maps.Clone(replacements)
	bound := t.BoundVariables()
	for _, variable := range bound {
		delete(local, variable.ID())
	}
	body := avoidCapture(t.args[0], bound, local)
	result, _ := QuantifyMember(bound, Substitute(body, local), t.ownerArity)
	return result
}

// The bound slice is a private copy owned by the reconstructed quantifier.
func avoidCapture(body *Type, bound []*Type, replacements map[ID]*Type) *Type {
	captured := replacementFreeVariables(replacements)
	renamed := make(map[ID]*Type)
	for i, variable := range bound {
		if captured[variable.ID()] {
			fresh := FreshArgument(variable)
			fresh.variableName = variable.variableName
			fresh.constraint = variable.constraint
			renamed[variable.ID()] = fresh
			bound[i] = fresh
		}
	}
	if len(renamed) == 0 {
		return body
	}
	return Substitute(body, renamed)
}

func replacementFreeVariables(replacements map[ID]*Type) map[ID]bool {
	captured := make(map[ID]bool)
	for _, replacement := range replacements {
		for id := range FreeVariables(replacement) {
			captured[id] = true
		}
	}
	return captured
}
