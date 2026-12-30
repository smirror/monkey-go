// Package builtin implements engine-independent standard functions.
package builtin

import (
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func runtimeError(format string, args ...any) *object.Error {
	return &object.Error{Kind: diagnostic.Runtime, Message: fmt.Sprintf(format, args...)}
}

func unary(name string, args []object.Object, convert func(object.Object) object.Object) object.Object {
	if len(args) != 1 {
		return runtimeError("wrong number of arguments to `%s`. got=%d, want=1", name, len(args))
	}
	return convert(args[0])
}

func unsupportedConversion(target object.ObjectType, value object.Object) object.Object {
	return runtimeError("cannot convert %s to %s", value.Type(), target)
}

// TypeOf returns the stable runtime type name, not a new type object.
func TypeOf(args ...object.Object) object.Object {
	return unary("type", args, func(value object.Object) object.Object {
		return &object.String{Value: string(value.Type())}
	})
}

// Int explicitly converts scalar values to a signed 64-bit integer.
func Int(args ...object.Object) object.Object {
	return unary("int", args, func(value object.Object) object.Object {
		return ConvertScalar(types.I64, value)
	})
}

// Float explicitly converts scalar values to a finite binary64 value.
func Float(args ...object.Object) object.Object {
	return unary("float", args, func(value object.Object) object.Object {
		return ConvertScalar(types.F64, value)
	})
}

// String formats a scalar value. It is not a general serialization operation.
func String(args ...object.Object) object.Object {
	return unary("string", args, func(value object.Object) object.Object {
		return ConvertScalar(types.Text, value)
	})
}

func toString(value object.Object) object.Object {
	switch value := value.(type) {
	case *object.String:
		return value
	case *object.Integer, *object.FixedInteger, *object.Boolean:
		return &object.String{Value: value.Inspect()}
	case *object.Float:
		return formatFloat(value)
	case *object.Float32:
		if !object.FiniteNumber(value) {
			return runtimeError("non-finite float value")
		}
		return &object.String{Value: value.Inspect()}
	default:
		return unsupportedConversion(object.STRING_OBJ, value)
	}
}

func formatFloat(value *object.Float) object.Object {
	if !isFinite(value.Value) {
		return runtimeError("non-finite float value")
	}
	return &object.String{Value: value.Inspect()}
}

// ConvertScalar is shared by checked type-name calls and primitive conversion
// functions. Defined-type wrapping also supports checked aggregate bases.
func ConvertScalar(target *types.Type, value object.Object) object.Object {
	if target.Kind() == types.Defined {
		return convertDefined(target, value)
	}
	if defined, ok := value.(object.DefinedValue); ok {
		if types.Equal(target, defined.DefinedType().DefinedBase()) {
			return defined.BaseValue()
		}
		return runtimeError("cannot convert %s to %s", defined.DefinedType().DefinedName(), target)
	}
	switch {
	case types.Equal(target, types.I64):
		return integerConversion.convert(value)
	case types.Equal(target, types.F64):
		return floatConversion.convert(value)
	case types.Equal(target, types.Text):
		return toString(value)
	case types.Equal(target, types.Bool):
		return toBoolIdentity(value)
	default:
		return ConvertFixed(target, value)
	}
}

func convertDefined(target *types.Type, value object.Object) object.Object {
	if types.Equal(target, object.ScalarDescriptor(value)) {
		return value
	}
	if defined, ok := value.(object.DefinedValue); ok {
		if types.Equal(target, defined.DefinedType().DefinedBase()) {
			return defined.BaseValue()
		}
	}
	if out, ok := object.NewDefinedValue(target, value); ok {
		return out
	}
	return runtimeError("cannot convert %s to %s", value.Type(), target.DefinedName())
}

func toBoolIdentity(value object.Object) object.Object {
	if b, ok := value.(*object.Boolean); ok {
		return b
	}
	return unsupportedConversion(object.BOOLEAN_OBJ, value)
}
