package builtin

import "monkey-go/src/object"

func mapTensor(t *object.Tensor, call Callback) object.Object {
	if t.Len() > denseLogicalLimit {
		return runtimeError("tensor map allocation limit exceeded")
	}
	values := make([]object.Object, t.Len())
	for i := range values {
		value, _ := t.FlatAt(i)
		result := call(value)
		if err := mappedValueError(result); err != nil {
			return err
		}
		values[i] = result
	}
	out, ok := object.NewTensor(t.Shape(), values)
	if !ok {
		return runtimeError("invalid mapped tensor")
	}
	return out
}
