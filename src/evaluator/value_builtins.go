package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

// LookupValueBuiltin exposes only context-independent prelude and standard
// module functions to other backends. Returning the existing object preserves
// identity and error semantics without invoking the interpreter.
func LookupValueBuiltin(name string) (*object.Builtin, bool) {
	switch name {
	case "int", "float", "string", "type", "range", "some", "none", "ok", "err":
		fn, ok := builtins[name]
		return fn, ok
	}
	for fn := range builtin.StandardFunctions() {
		if fn.Name == name {
			return fn.Value, true
		}
	}
	return nil, false
}

// LookupCollectionBuiltin exposes only callback-free collection operations.
// Callback execution is supplied separately by each backend.
func LookupCollectionBuiltin(name string) (*object.Builtin, bool) {
	switch name {
	case "iter", "take", "collect", "enumerate", "zip", "next", "close", "entries", "keys", "values", "remove", "merge", "len", "get", "push", "isSome", "unwrapOr", "isOk", "errorValue",
		"first", "last", "rest", "reverse", "format", "contains", "startsWith", "endsWith", "split", "replace", "trim", "upper", "lower",
		"shape", "rank", "size", "transpose", "sliceAxis", "flatten", "toArray", "toMatrix":
		op, _ := methods.Operation(name)
		fn, ok := builtins[op]
		return fn, ok
	default:
		return nil, false
	}
}
