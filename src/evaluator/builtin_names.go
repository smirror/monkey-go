package evaluator

import (
	"maps"
	"monkey-go/src/methods"
	"slices"
)

// BuiltinNames returns a stable snapshot of the interpreter's registered
// builtin names for a separate name-resolution/type-checking environment.
func BuiltinNames() []string {
	names := slices.Sorted(maps.Keys(builtins))
	return slices.DeleteFunc(names, methods.IsIntrinsicOperation)
}
