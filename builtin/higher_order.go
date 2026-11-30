package builtin

import "monkey-go/object"

// Callback consumes already evaluated arguments. The host resolves a callable
// and validates known arity before an operation begins (also for empty arrays).
// This boundary lets a future VM supply its own function representation.
type Callback func(...object.Object) object.Object
type ResolveCallback func(object.Object, int) (Callback, *object.Error)

func Map(resolve ResolveCallback, args ...object.Object) object.Object {
	return withArrayCallback("map", resolve, args, mapElements)
}

func Filter(resolve ResolveCallback, args ...object.Object) object.Object {
	return withArrayCallback("filter", resolve, args, filterElements)
}

func withArrayCallback(name string, resolve ResolveCallback, args []object.Object, operation func(*object.Array, Callback) object.Object) object.Object {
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
	return operation(array, call)
}

func mapElements(array *object.Array, call Callback) object.Object {
	elements := make([]object.Object, 0, len(array.Elements))
	for _, value := range array.Elements {
		result := call(value)
		if err := mappedValueError(result); err != nil {
			return err
		}
		elements = append(elements, result)
	}
	return &object.Array{Elements: elements}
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

func filterElements(array *object.Array, call Callback) object.Object {
	elements := make([]object.Object, 0, len(array.Elements))
	for _, value := range array.Elements {
		keep, err := predicateResult("filter", call(value))
		if err != nil {
			return err
		}
		if keep {
			elements = append(elements, value)
		}
	}
	return &object.Array{Elements: elements}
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
