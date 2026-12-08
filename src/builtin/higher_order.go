package builtin

import "monkey-go/src/object"

// Callback consumes already evaluated arguments. The host resolves a callable
// and validates known arity before an operation begins (also for empty arrays).
// This boundary lets a future VM supply its own function representation.
type Callback func(...object.Object) object.Object
type ResolveCallback func(object.Object, int) (Callback, *object.Error)

type elementTransform func(original, result object.Object) (object.Object, bool, *object.Error)

func Map(resolve ResolveCallback, args ...object.Object) object.Object {
	return withArrayCallback("map", resolve, args, mapResult)
}

func Filter(resolve ResolveCallback, args ...object.Object) object.Object {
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
	return &object.Array{Elements: elements}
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
