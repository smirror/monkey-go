package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/object"
)

// Use the same callable adapter as the collection functions. The engine
// resolves actual callable objects; the Result combinators own tag handling.
func init() {
	builtins["and_then"] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		return builtin.AndThen(resolveCallback, args...)
	}}
	builtins["or_else"] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		return builtin.OrElse(resolveCallback, args...)
	}}
}
