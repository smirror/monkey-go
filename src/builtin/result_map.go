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
	payload, success := value.Get()
	if success {
		return value
	}
	call, failure := resolve(args[1], 1)
	if failure != nil {
		return failure
	}
	mapped := call(payload)
	if failure, ok := mapped.(*object.Error); ok {
		return failure
	}
	result, valid := object.NewResult(mapped, false)
	if !valid {
		return runtimeError("mapErr callback must return a non-null value")
	}
	return result
}
