package builtin

import (
	"fmt"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

// Format also checks untyped calls and externally supplied bytecode.
func Format(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `format`. got=%d, want=2", len(args))
	}
	value := args[0]
	spec, ok := args[1].(*object.String)
	if !ok {
		return stringArgumentError("format", 2, args[1])
	}
	if err := methods.CheckFormat(object.ScalarDescriptor(value), spec.Value); err != nil {
		return runtimeError("%s", err)
	}
	if spec.Value == "" {
		return toString(value)
	}
	if !object.FiniteNumber(value) {
		return runtimeError("non-finite float value")
	}
	return &object.String{Value: fmt.Sprintf("%"+spec.Value, formatValue(value))}
}

func formatValue(value object.Object) any {
	switch v := value.(type) {
	case *object.String:
		return v.Value
	case *object.Integer:
		return v.Value
	case *object.FixedInteger:
		return v.BigValue()
	case *object.Float:
		return v.Value
	case *object.Float32:
		return v.Value
	}
	return nil
}
