package typecheck

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// A quantified value is retained unless the caller needs a single
// monomorphic callable or a monomorphic inference variable.
func (c *checker) specializeForContext(actual, expected *types.Type, span token.Span) *types.Type {
	if actual.Kind() != types.Quantified {
		return actual
	}
	switch expected.Kind() {
	case types.Function, types.Variable:
		return c.instantiate(actual, span)
	default:
		return actual
	}
}
