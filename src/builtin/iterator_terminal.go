package builtin

import "monkey-go/src/object"

func Fold(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 3 {
		return runtimeError("wrong number of arguments to `fold`. got=%d, want=3", len(args))
	}
	items, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return runtimeError("argument 1 to `fold` must be ITERATOR, got %s", args[0].Type())
	}
	call, failure := resolve(args[2], 2)
	if failure != nil {
		return failure
	}
	acc := args[1]
	cursor := items.Iterator()
	for value, more := cursor.Next(); more; value, more = cursor.Next() {
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
		acc = call(acc, value)
		if failure, ok := acc.(*object.Error); ok {
			return failure
		}
		if acc == nil || acc.Type() == object.NULL_OBJ {
			return runtimeError("fold callback must return a non-null value")
		}
	}
	return acc
}

func Find(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `find`. got=%d, want=2", len(args))
	}
	items, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return runtimeError("argument 1 to `find` must be ITERATOR, got %s", args[0].Type())
	}
	call, failure := resolve(args[1], 1)
	if failure != nil {
		return failure
	}
	cursor := items.Iterator()
	for value, more := cursor.Next(); more; value, more = cursor.Next() {
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
		result := call(value)
		keep, failure := predicateResult("find", result)
		if failure != nil {
			return failure
		}
		if keep {
			found, _ := object.NewSome(value)
			return found
		}
	}
	return None()
}

func Any(resolve ResolveCallback, args ...object.Object) object.Object {
	found := Find(resolve, args...)
	if _, ok := found.(*object.Error); ok {
		return found
	}
	option, ok := found.(*object.Option)
	if !ok {
		return runtimeError("any requires Iterator")
	}
	_, present := option.Get()
	return &object.Boolean{Value: present}
}

func All(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `all`. got=%d, want=2", len(args))
	}
	items, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return runtimeError("argument 1 to `all` must be ITERATOR, got %s", args[0].Type())
	}
	call, failure := resolve(args[1], 1)
	if failure != nil {
		return failure
	}
	cursor := items.Iterator()
	for value, more := cursor.Next(); more; value, more = cursor.Next() {
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
		keep, failure := predicateResult("all", call(value))
		if failure != nil {
			return failure
		}
		if !keep {
			return &object.Boolean{Value: false}
		}
	}
	return &object.Boolean{Value: true}
}
