package evaluator

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

// Bound constructor allocation explicitly, rather than allowing a valid
// int-sized product to exhaust the interpreter process.
const maxTensorZeroElements = sequence.MaxDenseElements

func evalTensorZeros(node callSite, env *object.Environment) object.Object {
	if len(node.Arguments) != 1 {
		return newError("Tensor.zeros requires one shape")
	}
	raw := eval(node.Arguments[0], env)
	if isEvaluationExit(raw) {
		return raw
	}
	return node.intrinsic(func() object.Object { return ApplySequence("zeros", node.TensorRankResult, []object.Object{raw}) })
}

func tensorZeros(raw object.Object, target *types.Type) object.Object {
	shape, ok := tensorDimensions(raw)
	if !ok {
		return newError("invalid tensor shape")
	}
	zero := numericZero(target.Arguments()[0])
	if zero == nil {
		return newError("Tensor.zeros requires a concrete primitive numeric type")
	}
	t, ok := object.NewFilledTensor(shape, zero, maxTensorZeroElements)
	if !ok {
		return newError("tensor shape product overflow or allocation limit exceeded")
	}
	return normalizeSequenceValue(t, target)
}
func tensorDimensions(value object.Object) ([]int, bool) {
	a, ok := value.(*object.Array)
	if !ok {
		return nil, false
	}
	out := make([]int, a.Len())
	for i := range out {
		v, _ := a.At(int64(i))
		n, ok := v.(*object.Integer)
		if !ok || n.Value < 0 || n.Value > int64(math.MaxInt) {
			return nil, false
		}
		out[i] = int(n.Value)
	}
	return out, true
}
func numericZero(t *types.Type) object.Object {
	switch {
	case types.Equal(t, types.I64):
		return &object.Integer{}
	case types.Equal(t, types.F64):
		return &object.Float{}
	case types.Equal(t, types.F32):
		return &object.Float32{}
	case t.Kind() == types.Integer:
		if v, ok := object.NewFixedInteger(t, 0); ok {
			return v
		}
	}
	return nil
}
func tensorCoordinates(t *object.Tensor, exprs []ast.Expression, env *object.Environment) ([]int64, bool, object.Object) {
	shape := t.Shape()
	if len(shape) != len(exprs) {
		return nil, false, nil
	}
	coords := make([]int64, len(exprs))
	for i, expr := range exprs {
		value := eval(expr, env)
		if isEvaluationExit(value) {
			return nil, false, value
		}
		n, ok := value.(*object.Integer)
		if !ok {
			return nil, false, withErrorSpan(newError("tensor index must be INTEGER"), expr.Span())
		}
		p, ok := sequence.Position(shape[i], n.Value)
		if !ok {
			return nil, false, nil
		}
		coords[i] = int64(p)
	}
	return coords, true, nil
}
func evalTensorSubscript(t *object.Tensor, exprs []ast.Expression, env *object.Environment) object.Object {
	coords, ok, failure := tensorCoordinates(t, exprs, env)
	if failure != nil {
		return failure
	}
	if !ok {
		return &object.Option{}
	}
	v, _ := t.At(coords...)
	return v
}
func captureTensorSlot(t *object.Tensor, exprs []ast.Expression, env *object.Environment) (updateSlot, object.Object) {
	coords, ok, failure := tensorCoordinates(t, exprs, env)
	if failure != nil {
		return updateSlot{}, failure
	}
	if !ok {
		return updateSlot{}, newError("tensor update index out of range or rank mismatch")
	}
	old, _ := t.At(coords...)
	return updateSlot{old: old, replace: func(value object.Object) object.Object {
		next, _ := t.With(value, coords...)
		return next
	}}, nil
}
