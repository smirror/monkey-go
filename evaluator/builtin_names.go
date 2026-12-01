package evaluator

import (
	"maps"
	"slices"
)

// BuiltinNames returns a stable snapshot of the interpreter's registered
// builtin names for a separate name-resolution/type-checking environment.
func BuiltinNames() []string {
	return slices.Sorted(maps.Keys(builtins))
}
