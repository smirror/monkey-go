package builtin

import "monkey-go/src/object"

func mapResultValue(resolve ResolveCallback, value *object.Result, callback object.Object) object.Object {
	payload, success := value.Get()
	if !success {
		return value
	}
	call, failure := resolve(callback, 1)
	if failure != nil {
		return failure
	}
	mapped := call(payload)
	if failure, ok := mapped.(*object.Error); ok {
		return failure
	}
	result, valid := object.NewResult(mapped, true)
	if !valid {
		return runtimeError("map callback must return a non-null value")
	}
	return result
}

func mapOption(resolve ResolveCallback, value *object.Option, callback object.Object) object.Object {
	payload, present := value.Get()
	if !present {
		return value
	}
	call, failure := resolve(callback, 1)
	if failure != nil {
		return failure
	}
	mapped := call(payload)
	if failure := mappedValueError(mapped); failure != nil {
		return failure
	}
	result, valid := object.NewSome(mapped)
	if !valid {
		return runtimeError("map callback must return a non-null value")
	}
	return result
}

func optionChain(name string, onSome bool, resolve ResolveCallback, args []object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `%s`. got=%d, want=2", name, len(args))
	}
	value, ok := args[0].(*object.Option)
	if !ok {
		return runtimeError("argument 1 to `%s` must be OPTION, got %s", name, args[0].Type())
	}
	payload, present := value.Get()
	if present != onSome {
		return value
	}
	arity := 1
	if !onSome {
		arity = 0
	}
	call, failure := resolve(args[1], arity)
	if failure != nil {
		return failure
	}
	var result object.Object
	if onSome {
		result = call(payload)
	} else {
		result = call()
	}
	if _, ok := result.(*object.Option); ok {
		return result
	}
	if _, ok := result.(*object.Error); ok {
		return result
	}
	return runtimeError("%s callback must return Option", name)
}
