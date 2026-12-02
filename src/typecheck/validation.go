package typecheck

import (
	"monkey-go/src/types"
	"slices"
)

func validHashKeys(t *types.Type) bool {
	if t.Kind() == types.HashMap && !hashable(t.Arguments()[0]) {
		return false
	}
	if slices.ContainsFunc(t.Arguments(), func(arg *types.Type) bool {
		return !validHashKeys(arg)
	}) {
		return false
	}
	return !slices.ContainsFunc(t.Parameters(), func(param types.Parameter) bool {
		return !validHashKeys(param.Type)
	})
}
