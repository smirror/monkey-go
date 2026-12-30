package builtin

import "monkey-go/src/object"

// Range builds the shared lazy numeric iterator without allocating its elements.
func Range(args ...object.Object) object.Object {
	if len(args) < 1 || len(args) > 3 {
		return runtimeError("wrong number of arguments to `range`. got=%d, want=1..3", len(args))
	}
	var values [3]int64
	for i, arg := range args {
		n, ok := arg.(*object.Integer)
		if !ok {
			return runtimeError("argument %d to `range` must be INTEGER, got %s", i+1, arg.Type())
		}
		values[i] = n.Value
	}
	start, stop, step := int64(0), values[0], int64(1)
	if len(args) >= 2 {
		start, stop = values[0], values[1]
	}
	if len(args) == 3 {
		step = values[2]
	}
	if step == 0 {
		return runtimeError("range step cannot be zero")
	}
	return &object.Range{Start: start, Stop: stop, Step: step}
}
