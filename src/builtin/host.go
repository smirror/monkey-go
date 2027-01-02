package builtin

import "monkey-go/src/object"

// I64Host dispatches only the names explicitly granted by the embedder.
// It runs synchronously. False reports a missing or failed callback.
type I64Host func(name string, value int64) (int64, bool)

func CallI64(host I64Host) object.BuiltinFunction {
	return host.Observed(nil)
}

// Observed reports valid selectors even when the host capability is absent.
func (host I64Host) Observed(observe func(string)) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		if len(args) != 2 {
			return runtimeError("callI64 requires a String and an i64")
		}
		name, named := args[0].(*object.String)
		value, integer := args[1].(*object.Integer)
		if !named || !integer {
			return runtimeError("callI64 requires a String and an i64")
		}
		if observe != nil {
			observe(name.Value)
		}
		if host == nil {
			return dataError("permission_denied")
		}
		n, ok := host(name.Value, value.Value)
		if !ok {
			return dataError("callback_failed")
		}
		return Ok(&object.Integer{Value: n})
	}
}
