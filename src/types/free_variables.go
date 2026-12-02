package types

// FreeVariables excludes every lexical quantifier, including nested
// quantifiers in parameter or result positions.
func FreeVariables(t *Type) map[ID]*Type {
	out := make(map[ID]*Type)
	collectFreeVariables(t, nil, out)
	return out
}

func collectFreeVariables(t *Type, bound map[ID]bool, out map[ID]*Type) {
	switch t.Kind() {
	case Invalid:
		return
	case Variable:
		if !bound[t.ID()] {
			out[t.ID()] = t
		}
		return
	case Quantified:
		bound = withBoundVariables(bound, t.bound)
	}
	for _, child := range t.args {
		collectFreeVariables(child, bound, out)
	}
	for _, param := range t.params {
		collectFreeVariables(param.Type, bound, out)
	}
}

