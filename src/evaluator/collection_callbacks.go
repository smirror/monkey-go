package evaluator

import (
	"monkey-go/src/builtin"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

// Register after initialization: callback invocation re-enters Eval, which
// itself resolves builtins. The runtime registry retains stable identities.
func init() {
	builtins["use"] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		return builtin.StreamUse(resolveCallback, args...)
	}}
	builtins["flatMap"] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		return builtin.FlatMap(resolveCallback, args...)
	}}
	builtins[methods.Map] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		if isLazyIteratorReceiver(args) {
			return lazyIteratorCallback(false, args)
		}
		return builtin.Map(resolveCallback, args...)
	}}
	builtins[methods.Filter] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		if isLazyIteratorReceiver(args) {
			return lazyIteratorCallback(true, args)
		}
		return builtin.Filter(resolveCallback, args...)
	}}
	builtins["sort"] = &object.Builtin{Fn: func(args ...object.Object) object.Object {
		return builtin.Sort(resolveCallback, args...)
	}}
}

// The array elements are already evaluated, including when the callback's
// parameters are by-name. Only the host adapter knows interpreter functions.
func resolveCallback(value object.Object, arity int) (builtin.Callback, *object.Error) {
	switch fn := value.(type) {
	case *object.Function:
		if len(fn.Parameters) != arity {
			return nil, newError("wrong number of callback arguments. got=%d, want=%d", arity, len(fn.Parameters))
		}
	case *object.Builtin:
	default:
		return nil, newError("callback must be a function, got %s", value.Type())
	}
	return func(args ...object.Object) object.Object {
		return applyFunction(value, args)
	}, nil
}
