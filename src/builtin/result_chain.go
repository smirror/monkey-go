package builtin

import "monkey-go/src/object"

// AndThen invokes a Result-returning callback only on success. OrElse
// invokes one only on failure. Both preserve the inactive Result unchanged.
func AndThen(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) > 0 {
		if _, ok := args[0].(*object.Option); ok {
			return optionChain("andThen", true, resolve, args)
		}
	}
	return chainResult("andThen", true, resolve, args)
}

func OrElse(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) > 0 {
		if _, ok := args[0].(*object.Option); ok {
			return optionChain("orElse", false, resolve, args)
		}
	}
	return chainResult("orElse", false, resolve, args)
}

func chainResult(name string, onSuccess bool, resolve ResolveCallback, args []object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `%s`. got=%d, want=2", name, len(args))
	}
	result, ok := args[0].(*object.Result)
	if !ok {
		return runtimeError("argument 1 to `%s` must be RESULT, got %s", name, args[0].Type())
	}
	call, err := resolve(args[1], 1)
	if err != nil {
		return err
	}
	value, success := result.Get()
	if success != onSuccess {
		return result
	}
	return callbackResult(name, call(value))
}

func callbackResult(name string, value object.Object) object.Object {
	switch value.(type) {
	case *object.Result, *object.Error:
		return value
	default:
		return runtimeError("%s callback must return RESULT", name)
	}
}
