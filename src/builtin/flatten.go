package builtin

import "monkey-go/src/object"

// FlattenSequence removes axes in logical row-major order, not backing
// order. Array has only one axis even if its elements are themselves arrays.
func FlattenSequence(args ...object.Object) object.Object {
	return unary("flatten", args, flattenSequence)
}
func flattenSequence(value object.Object) object.Object {
	if array, ok := value.(*object.Array); ok {
		return array
	}
	t, ok := sequenceTensor(value)
	if !ok {
		return runtimeError("flatten requires Array, Matrix or Tensor")
	}
	view, ok := t.Reshape([]int{t.Len()})
	if !ok {
		return runtimeError("invalid flatten shape")
	}
	out, ok := view.AsArray()
	if !ok {
		return runtimeError("invalid flatten result")
	}
	return out
}
