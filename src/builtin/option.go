package builtin

import "monkey-go/src/object"

// Some explicitly wraps an ordinary non-null value.
func Some(args ...object.Object) object.Object {
	return unary("some", args, someValue)
}

func someValue(value object.Object) object.Object {
	option, ok := object.NewSome(value)
	if !ok {
		return runtimeError("some requires a non-null value")
	}
	return option
}

// None constructs an absent Option, not a legacy NULL value.
func None(args ...object.Object) object.Object {
	if len(args) != 0 {
		return runtimeError("wrong number of arguments to `none`. got=%d, want=0", len(args))
	}
	return &object.Option{}
}

// IsSome tests presence, independently of the truthiness of the payload.
func IsSome(args ...object.Object) object.Object {
	return unary("is_some", args, optionPresence)
}

func optionPresence(value object.Object) object.Object {
	option, ok := value.(*object.Option)
	if !ok {
		return runtimeError("argument to `is_some` must be OPTION, got %s", value.Type())
	}
	_, present := option.Get()
	return &object.Boolean{Value: present}
}

// UnwrapOr explicitly obtains a present Option or successful Result payload,
// or the supplied fallback. Both arguments are evaluated eagerly.
func UnwrapOr(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `unwrap_or`. got=%d, want=2", len(args))
	}
	switch value := args[0].(type) {
	case *object.Option:
		payload, present := value.Get()
		return payloadOr(payload, present, args[1])
	case *object.Result:
		payload, success := value.Get()
		return payloadOr(payload, success, args[1])
	default:
		return runtimeError("argument 1 to `unwrap_or` must be OPTION or RESULT, got %s", args[0].Type())
	}
}

func payloadOr(value object.Object, present bool, fallback object.Object) object.Object {
	if present {
		return value
	}
	return fallback
}
