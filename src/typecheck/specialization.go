package typecheck

import "monkey-go/src/types"

// A quantified value is retained unless the caller needs a single
// monomorphic callable or a monomorphic inference variable.
func specializeForContext(actual, expected *types.Type) *types.Type {
	if actual.Kind() != types.Quantified {
		return actual
	}
	switch expected.Kind() {
	case types.Function, types.Variable:
		return types.Instantiate(actual)
	default:
		return actual
	}
}
