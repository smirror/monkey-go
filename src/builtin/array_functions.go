package builtin

import "monkey-go/src/object"

// First and Last return explicit Options, like get(array, index).
func First(args ...object.Object) object.Object {
	return arrayUnary("first", args, func(array *object.Array) object.Object {
		return arrayAt(array, 0)
	})
}

func Last(args ...object.Object) object.Object {
	return arrayUnary("last", args, func(array *object.Array) object.Object {
		return arrayAt(array, -1)
	})
}

// Rest returns a fresh array, including an empty array for an empty input.
func Rest(args ...object.Object) object.Object {
	return arrayUnary("rest", args, arrayTail)
}

func arrayTail(array *object.Array) object.Object {
	if len(array.Elements) == 0 {
		return &object.Array{}
	}
	elements := make([]object.Object, len(array.Elements)-1)
	copy(elements, array.Elements[1:])
	return &object.Array{Elements: elements}
}

func arrayUnary(name string, args []object.Object, apply func(*object.Array) object.Object) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		array, ok := value.(*object.Array)
		if !ok {
			return runtimeError("argument to `%s` must be ARRAY, got %s", name, value.Type())
		}
		return apply(array)
	})
}
