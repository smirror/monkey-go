package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// The checker has established element-type invariance. The conversion
// changes only the outer sequence representation, never the elements.
func widenSequenceValue(value object.Object, target *types.Type) object.Object {
	switch target.Kind() {
	case types.Tensor:
		if _, known := target.SequenceRank(); known {
			return value
		}
		return widenTensor(value)
	case types.Option:
		return widenSequenceOption(value, target.Arguments()[0])
	case types.Result:
		return widenSequenceResult(value, target)
	default:
		return value
	}
}

func widenTensor(value object.Object) object.Object {
	switch v := value.(type) {
	case *object.Array:
		t, ok := v.ToTensor()
		if !ok {
			return newError("invalid array tensor backing")
		}
		return t
	case *object.Matrix:
		return v.ToTensor()
	case *object.Tensor:
		return v
	default:
		return newError("cannot widen non-sequence to Tensor")
	}
}

func widenSequenceOption(value object.Object, target *types.Type) object.Object {
	v, ok := value.(*object.Option)
	if !ok {
		return newError("invalid checked Option rank widening")
	}
	payload, present := v.Get()
	if !present {
		return value
	}
	out := widenSequenceValue(payload, target)
	if isEvaluationExit(out) {
		return out
	}
	return builtin.Some(out)
}

func widenSequenceResult(value object.Object, target *types.Type) object.Object {
	v, ok := value.(*object.Result)
	if !ok {
		return newError("invalid checked Result rank widening")
	}
	payload, success := v.Get()
	index := 1
	if success {
		index = 0
	}
	out := widenSequenceValue(payload, target.Arguments()[index])
	if isEvaluationExit(out) {
		return out
	}
	result, ok := object.NewResult(out, success)
	if !ok {
		return newError("invalid checked Result payload")
	}
	return result
}
