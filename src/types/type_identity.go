package types

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func canonicalType(t *Type, names map[ID]string, depth int) string {
	switch t.Kind() {
	case Variable:
		if name := names[t.ID()]; name != "" {
			return name
		}
	case Quantified:
		return canonicalQuantified(t, names, depth)
	case Function:
		return canonicalCallable(t, names, depth)
	case Struct, Enum:
		if t.nominal != nil {
			return string(t.nominal.id) + "<" + strings.Join(canonicalArguments(t.args, names, depth), ",") + ">"
		}
	case Tensor:
		return canonicalTensor(t, names, depth)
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

func canonicalQuantified(t *Type, names map[ID]string, depth int) string {
	local := maps.Clone(names)
	if local == nil {
		local = make(map[ID]string)
	}
	var constraints []string
	for i, variable := range t.bound {
		local[variable.ID()] = fmt.Sprintf("@%d.%d", depth, i)
		if variable.IsNatural() {
			constraints = append(constraints, fmt.Sprintf("%d:nat", i))
		}
		if variable.constraint != nil {
			constraints = append(constraints, fmt.Sprintf("%d:%s", i, variable.constraint.ID()))
		}
	}
	prefix := fmt.Sprintf("forall[%d]", len(t.bound))
	if len(constraints) != 0 {
		prefix += "<" + strings.Join(constraints, ",") + ">"
	}
	return prefix + "(" + canonicalType(t.args[0], local, depth+1) + ")"
}

func canonicalCallable(t *Type, names map[ID]string, depth int) string {
	params := make([]string, len(t.params))
	for i, param := range t.params {
		params[i] = canonicalType(param.Type, names, depth)
		if param.ByName {
			params[i] = "lazy " + params[i]
		}
	}
	return "fn(" + strings.Join(params, ",") + ")->" + canonicalType(t.args[0], names, depth)
}
