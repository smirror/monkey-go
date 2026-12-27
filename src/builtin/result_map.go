package builtin

import "monkey-go/src/object"

func MapErr(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `mapErr`. got=%d, want=2", len(args))
	}
	value, ok := args[0].(*object.Result)
	if !ok {
		return runtimeError("argument 1 to `mapErr` must be RESULT, got %s", args[0].Type())
	}
	return mapResultValue("mapErr", false, resolve, value, args[1])
}

func mapResultValue(name string, onSuccess bool, resolve ResolveCallback, value *object.Result, callback object.Object) object.Object {
	payload, success := value.Get()
	if success != onSuccess {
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
	result, valid := object.NewResult(mapped, success)
	if !valid {
		return runtimeError("%s callback must return a non-null value", name)
	}
	return result
}
