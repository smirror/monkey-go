package builtin

import "monkey-go/src/object"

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
	return someValue(mapped)
}

func optionChain(name string, onSome bool, resolve ResolveCallback, value *object.Option, callback object.Object) object.Object {
	payload, present := value.Get()
	if present != onSome {
		return value
	}
	// The fallback has no payload, unlike Result.orElse which passes an error.
	var input []object.Object
	if present {
		input = []object.Object{payload}
	}
	call, failure := resolve(callback, len(input))
	if failure != nil {
		return failure
	}
	result := call(input...)
	switch result.(type) {
	case *object.Option, *object.Error:
		return result
	default:
		return runtimeError("%s callback must return Option", name)
	}
}
