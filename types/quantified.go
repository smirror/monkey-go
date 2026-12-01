package types

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Quantify creates a first-class universally quantified callable. Its ID is
// alpha-canonical: renaming bound variables does not change type identity.
// Free variables of surrounding generic functions remain free.
func Quantify(variables []*Type, body *Type) (*Type, error) {
	if body.Kind() != Function || len(variables) == 0 {
		return nil, fmt.Errorf("quantification requires a callable and at least one type parameter")
	}
	free := FreeVariables(body)
	seen := make(map[ID]bool, len(variables))
	for _, variable := range variables {
		if variable.Kind() != Variable || seen[variable.ID()] || free[variable.ID()] == nil {
			return nil, fmt.Errorf("invalid or unused quantified type parameter")
		}
		seen[variable.ID()] = true
	}
	t := &Type{kind: Quantified, args: []*Type{body}, bound: slices.Clone(variables)}
	t.id = ID(canonicalType(t, nil, 0))
	return t, nil
}

func canonicalType(t *Type, names map[ID]string, depth int) string {
	switch t.Kind() {
	case Variable:
		if name := names[t.ID()]; name != "" {
			return name
		}
	case Quantified:
		local := maps.Clone(names)
		if local == nil {
			local = make(map[ID]string)
		}
		for i, variable := range t.bound {
			local[variable.ID()] = fmt.Sprintf("@%d.%d", depth, i)
		}
		return fmt.Sprintf("forall[%d](%s)", len(t.bound), canonicalType(t.args[0], local, depth+1))
	case Function:
		params := make([]string, len(t.params))
		for i, param := range t.params {
			params[i] = canonicalType(param.Type, names, depth)
			if param.ByName {
				params[i] = "lazy " + params[i]
			}
		}
		return "fn(" + strings.Join(params, ",") + ")->" + canonicalType(t.args[0], names, depth)
	case Union:
		members := canonicalArguments(t.args, names, depth)
		slices.Sort(members)
		return "Union<" + strings.Join(members, ",") + ">"
	default:
		if name, _ := constructor(t.Kind()); name != "" {
			return name + "<" + strings.Join(canonicalArguments(t.args, names, depth), ",") + ">"
		}
	}
	return t.String()
}

func canonicalArguments(args []*Type, names map[ID]string, depth int) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = canonicalType(arg, names, depth)
	}
	return out
}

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
		bound = maps.Clone(bound)
		if bound == nil {
			bound = make(map[ID]bool)
		}
		for _, variable := range t.bound {
			bound[variable.ID()] = true
		}
	}
	for _, child := range t.args {
		collectFreeVariables(child, bound, out)
	}
	for _, param := range t.params {
		collectFreeVariables(param.Type, bound, out)
	}
}

// Instantiate replaces only the outer quantified variables with fresh
// inference variables. Inner quantified parameters remain universally bound.
func Instantiate(t *Type) *Type {
	if t.Kind() != Quantified {
		return t
	}
	replacements := make(map[ID]*Type, len(t.bound))
	for _, variable := range t.bound {
		replacements[variable.ID()] = FreshVariable()
	}
	return Substitute(t.args[0], replacements)
}

// Substitute is simultaneous and capture avoiding. It is independent of
// Solver equality constraints and never mutates a type descriptor.
func Substitute(t *Type, replacements map[ID]*Type) *Type {
	if t.Kind() == Invalid {
		return t
	}
	if t.Kind() == Variable {
		if replacement := replacements[t.ID()]; replacement != nil {
			return replacement
		}
		return t
	}
	if t.Kind() == Quantified {
		return substituteQuantified(t, replacements)
	}
	if len(t.args) == 0 {
		return t
	}
	args := make([]*Type, len(t.args))
	for i, arg := range t.args {
		args[i] = Substitute(arg, replacements)
	}
	switch t.Kind() {
	case Union:
		joined, _ := Join(args...)
		return joined
	case Function:
		params := t.Parameters()
		for i, param := range params {
			params[i].Type = Substitute(param.Type, replacements)
		}
		fn, _ := Callable(params, args[0])
		return fn
	default:
		applied, _ := Apply(t.Kind(), args...)
		return applied
	}
}

func substituteQuantified(t *Type, replacements map[ID]*Type) *Type {
	local := maps.Clone(replacements)
	body := t.args[0]
	bound := t.BoundVariables()
	captured := make(map[ID]bool)
	for _, variable := range bound {
		delete(local, variable.ID())
	}
	for _, replacement := range local {
		for id := range FreeVariables(replacement) {
			captured[id] = true
		}
	}
	renamed := make(map[ID]*Type)
	for i, variable := range bound {
		if captured[variable.ID()] {
			fresh := FreshVariable()
			fresh.variableName = variable.variableName
			renamed[variable.ID()] = fresh
			bound[i] = fresh
		}
	}
	if len(renamed) != 0 {
		body = Substitute(body, renamed)
	}
	result, _ := Quantify(bound, Substitute(body, local))
	return result
}
