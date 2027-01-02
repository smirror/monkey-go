package methods

import (
	"slices"

	"monkey-go/src/types"
)

const (
	Map            = "map"
	Filter         = "filter"
	TransformArity = 2 // receiver plus one callback, as in bytecode and builtin calls
)

// Transform describes intrinsic calls only, after user method resolution.
// All verifier support is partial; Stream requires a bounded input contract.
type Transform struct {
	Name          string
	Arity         int
	Receivers     []types.Kind
	Evaluator, VM bool
}

// Transforms returns fresh receiver lists, never mutable registry state.
func Transforms() []Transform {
	return []Transform{
		{Name: Map, Arity: TransformArity, Evaluator: true, VM: true,
			Receivers: []types.Kind{types.Array, types.Matrix, types.Tensor, types.Iterator, types.Stream, types.Option, types.None, types.Result}},
		{Name: Filter, Arity: TransformArity, Evaluator: true, VM: true,
			Receivers: []types.Kind{types.Array, types.Iterator, types.Stream}},
	}
}

func (m Transform) Supports(receiver types.Kind) bool {
	return slices.Contains(m.Receivers, receiver)
}
