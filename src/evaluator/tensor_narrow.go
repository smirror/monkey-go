package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalTensorNarrow(node callSite, env *object.Environment) object.Object {
	if len(node.Arguments) != 1 {
		return newError("Tensor.narrow requires one value")
	}
	value := eval(node.Arguments[0], env)
	if isEvaluationExit(value) {
		return value
	}
	return node.intrinsic(func() object.Object { return ApplySequence("narrow", node.TensorNarrowTarget, []object.Object{value}) })
}

func narrowTensor(value object.Object, target *types.Type) object.Object {
	tensor, ok := value.(*object.Tensor)
	if !ok {
		return newError("Tensor.narrow requires Tensor")
	}
	out, ok := fixedTensorValue(tensor, target)
	if !ok {
		return &object.Option{}
	}
	return builtin.Some(out)
}

// Convert a checked rank to its canonical physical representation. Matrix
// shares immutable layout; rank-one materializes in logical row-major order.
func fixedTensorValue(t *object.Tensor, target *types.Type) (object.Object, bool) {
	rank, known := target.SequenceRank()
	if !known || len(t.Shape()) != rank {
		return nil, false
	}
	switch target.Kind() {
	case types.Array:
		array, ok := t.AsArray()
		return array, ok
	case types.Matrix:
		matrix, ok := t.AsMatrix()
		return matrix, ok
	default:
		return t, true
	}
}
