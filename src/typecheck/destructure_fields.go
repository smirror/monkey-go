package typecheck

import "monkey-go/src/types"

// A destructuring let is irrefutable. Every alternative must have the
// required shape. Preserve the declared positional types rather than
// splitting tagged values into match regions (which would widen them).
func destructureFields(typ *types.Type, arity int) ([]*types.Type, bool) {
	switch typ.Kind() {
	case types.Never:
		fields := make([]*types.Type, arity)
		for i := range fields {
			fields[i] = types.NeverType
		}
		return fields, true
	case types.Tuple:
		fields := typ.Arguments()
		return fields, len(fields) == arity
	case types.Union:
		return unionDestructureFields(typ.Arguments(), arity)
	default:
		return nil, false
	}
}

func unionDestructureFields(alternatives []*types.Type, arity int) ([]*types.Type, bool) {
	positions := make([][]*types.Type, arity)
	for _, alternative := range alternatives {
		fields, ok := destructureFields(alternative, arity)
		if !ok {
			return nil, false
		}
		for i, field := range fields {
			positions[i] = append(positions[i], field)
		}
	}
	result := make([]*types.Type, arity)
	for i, position := range positions {
		result[i], _ = types.Join(position...)
	}
	return result, true
}
