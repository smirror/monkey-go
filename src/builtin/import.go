package builtin

import "monkey-go/src/object"

// Import wraps a host-supplied module loader. No loader means no module
// access; the default evaluator cannot open files through this builtin.
func Import(load func(string) object.Object) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		return unary("import", args, func(value object.Object) object.Object {
			name, ok := value.(*object.String)
			if !ok {
				return stringArgumentError("import", 1, value)
			}
			if load == nil {
				return runtimeError("module loading is disabled")
			}
			return load(name.Value)
		})
	}
}
