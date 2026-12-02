package builtin

import "monkey-go/src/object"

func Ok(args ...object.Object) object.Object {
	return resultConstructor("ok", true, args)
}

func Err(args ...object.Object) object.Object {
	return resultConstructor("err", false, args)
}

func resultConstructor(name string, success bool, args []object.Object) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		result, valid := object.NewResult(value, success)
		if !valid {
			return runtimeError("%s requires an ordinary non-null value", name)
		}
		return result
	})
}

func IsOK(args ...object.Object) object.Object {
	return unary("is_ok", args, func(value object.Object) object.Object {
		result, ok := value.(*object.Result)
		if !ok {
			return runtimeError("argument to `is_ok` must be RESULT, got %s", value.Type())
		}
		_, success := result.Get()
		return &object.Boolean{Value: success}
	})
}

// ErrorValue returns an Option containing the failure payload, if any.
func ErrorValue(args ...object.Object) object.Object {
	return unary("error_value", args, func(value object.Object) object.Object {
		result, ok := value.(*object.Result)
		if !ok {
			return runtimeError("argument to `error_value` must be RESULT, got %s", value.Type())
		}
		payload, success := result.Get()
		if success {
			return &object.Option{}
		}
		return someValue(payload)
	})
}
