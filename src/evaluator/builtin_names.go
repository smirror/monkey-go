package evaluator

import (
	"maps"
	"monkey-go/src/methods"
	"slices"
	"sync"
)

// BuiltinNames returns a stable snapshot of the interpreter's registered
// builtin names for a separate name-resolution/type-checking environment.
func BuiltinNames() []string {
	return slices.Clone(registeredNames())
}

// Registration finishes in package init functions.
var registeredNames = sync.OnceValue(func() []string {
	names := slices.Sorted(maps.Keys(builtins))
	return slices.DeleteFunc(names, methods.IsIntrinsicOperation)
})
