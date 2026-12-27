package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/object"
)

func init() {
	builtins["fold"] = &object.Builtin{Fn: func(args ...object.Object) object.Object { return builtin.Fold(resolveCallback, args...) }}
	builtins["find"] = &object.Builtin{Fn: func(args ...object.Object) object.Object { return builtin.Find(resolveCallback, args...) }}
	builtins["any"] = &object.Builtin{Fn: func(args ...object.Object) object.Object { return builtin.Any(resolveCallback, args...) }}
	builtins["all"] = &object.Builtin{Fn: func(args ...object.Object) object.Object { return builtin.All(resolveCallback, args...) }}
	builtins["map_err"] = &object.Builtin{Fn: func(args ...object.Object) object.Object { return builtin.MapErr(resolveCallback, args...) }}
}
