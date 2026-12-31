package builtin

import "monkey-go/src/object"

// Callback consumes already evaluated arguments. The host resolves a callable
// and validates known arity before an operation begins (also for empty arrays).
// This boundary lets a future VM supply its own function representation.
type Callback func(...object.Object) object.Object
type ResolveCallback func(object.Object, int) (Callback, *object.Error)

type elementTransform func(original, result object.Object) (object.Object, bool, *object.Error)

func Map(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) == 2 {
		switch receiver := args[0].(type) {
		case *object.Option:
			return mapOption(resolve, receiver, args[1])
		case *object.Result:
			return mapResultValue("map", resolve, receiver, args[1])
		case *Stream:
			return receiver.transform(resolve, args[1], mapResult)
		case *object.Tensor:
			return mapTensorCallback(resolve, receiver, args[1])
		case *object.Matrix:
			return mapMatrixCallback(resolve, receiver, args[1])
		}
	}
	return withArrayCallback("map", resolve, args, mapResult)
}

// Preserve the existing Array map callback contract and row-major order
// without constructing intermediate row arrays or rechecking rectangularity
// from nested arrays. NewMatrix owns its input and retains element identity.
func mapMatrix(matrix *object.Matrix, call Callback) object.Object {
	rows, columns := matrix.Shape()
	elements := make([]object.Object, 0, rows*columns)
	for r := 0; r < rows; r++ {
		for c := 0; c < columns; c++ {
			value, ok := matrix.At(int64(r), int64(c))
			if !ok {
				return runtimeError("invalid matrix shape")
			}
			result := call(value)
			if err := mappedValueError(result); err != nil {
				return err
			}
			elements = append(elements, result)
		}
	}
	out, ok := object.NewMatrix(rows, columns, elements)
	if !ok {
		return runtimeError("invalid mapped matrix")
	}
	return out
}

func Filter(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) == 2 {
		if s, ok := args[0].(*Stream); ok {
			return s.transform(resolve, args[1], filterResult)
		}
	}
	return withArrayCallback("filter", resolve, args, filterResult)
}

func withArrayCallback(name string, resolve ResolveCallback, args []object.Object, transform elementTransform) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `%s`. got=%d, want=2", name, len(args))
	}
	array, ok := args[0].(*object.Array)
	if !ok {
		return runtimeError("argument 1 to `%s` must be ARRAY, got %s", name, args[0].Type())
	}
	call, err := resolve(args[1], 1)
	if err != nil {
		return err
	}
	return collectElements(array, call, transform)
}

func collectElements(array *object.Array, call Callback, transform elementTransform) object.Object {
	elements := make([]object.Object, 0, array.Len())
	it := array.Iterator()
	for value, ok := it.Next(); ok; value, ok = it.Next() {
		result, keep, err := transform(value, call(value))
		if err != nil {
			return err
		}
		if keep {
			elements = append(elements, result)
		}
	}
	return array.Rebuild(elements)
}

func mapResult(_ object.Object, result object.Object) (object.Object, bool, *object.Error) {
	return result, true, mappedValueError(result)
}

func mappedValueError(result object.Object) *object.Error {
	if err, ok := result.(*object.Error); ok {
		return err
	}
	if result == nil || result.Type() == object.NULL_OBJ {
		return runtimeError("map callback must return a non-null value")
	}
	return nil
}

func filterResult(value, result object.Object) (object.Object, bool, *object.Error) {
	keep, err := predicateResult("filter", result)
	return value, keep, err
}

func predicateResult(name string, result object.Object) (bool, *object.Error) {
	switch value := result.(type) {
	case *object.Error:
		return false, value
	case *object.Boolean:
		return value.Value, nil
	default:
		return false, runtimeError("%s callback must return BOOLEAN", name)
	}
}

func mapMatrixCallback(resolve ResolveCallback, m *object.Matrix, callback object.Object) object.Object {
	call, err := resolve(callback, 1)
	if err != nil {
		return err
	}
	return mapMatrix(m, call)
}
func mapTensorCallback(resolve ResolveCallback, t *object.Tensor, callback object.Object) object.Object {
	call, err := resolve(callback, 1)
	if err != nil {
		return err
	}
	return mapTensor(t, call)
}
