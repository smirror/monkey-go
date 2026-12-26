package builtin

import "monkey-go/src/object"

func Enumerate(args ...object.Object) object.Object {
	if len(args) != 1 {
		return runtimeError("enumerate requires one receiver")
	}
	plan, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return runtimeError("enumerate requires Iterator")
	}
	return plan.Enumerate()
}

func Zip(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("zip requires two iterators")
	}
	left, a := args[0].(*object.IteratorPlan)
	right, b := args[1].(*object.IteratorPlan)
	if !a || !b {
		return runtimeError("zip requires two iterators")
	}
	return left.Zip(right)
}

func FlatMap(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("flatMap requires one function")
	}
	plan, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return runtimeError("flatMap requires Iterator")
	}
	fn, err := resolve(args[1], 1)
	if err != nil {
		return err
	}
	return plan.FlatMap(func(v object.Object) object.Object { return fn(v) })
}
