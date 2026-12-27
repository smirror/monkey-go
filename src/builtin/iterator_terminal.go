package builtin

import "monkey-go/src/object"

// A terminal creates one fresh cursor. Validate the callback even when the
// source is empty, and never advance past the answer or a diagnostic.
func terminal(name string, arity int, resolve ResolveCallback, args []object.Object) (object.Iterator, Callback, *object.Error) {
	if len(args) != arity {
		return nil, nil, runtimeError("wrong number of arguments to `%s`. got=%d, want=%d", name, len(args), arity)
	}
	items, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return nil, nil, runtimeError("argument 1 to `%s` must be ITERATOR, got %s", name, args[0].Type())
	}
	call, failure := resolve(args[arity-1], arity-1)
	if failure != nil {
		return nil, nil, failure
	}
	return items.Iterator(), call, nil
}

func Fold(resolve ResolveCallback, args ...object.Object) object.Object {
	cursor, call, failure := terminal("fold", 3, resolve, args)
	if failure != nil {
		return failure
	}
	acc := args[1]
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
	return searchIterator("find", resolve, args)
}

func Any(resolve ResolveCallback, args ...object.Object) object.Object {
	return searchIterator("any", resolve, args)
}

func All(resolve ResolveCallback, args ...object.Object) object.Object {
	return searchIterator("all", resolve, args)
}

func searchIterator(name string, resolve ResolveCallback, args []object.Object) object.Object {
	cursor, call, failure := terminal(name, 2, resolve, args)
	if failure != nil {
		return failure
	}
	// all stops on the first counterexample; any and find on the first match.
	stopOn := name != "all"
	for value, more := cursor.Next(); more; value, more = cursor.Next() {
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
		match, failure := predicateResult(name, call(value))
		if failure != nil {
			return failure
		}
		if match != stopOn {
			continue
		}
		if name == "find" {
			return someValue(value)
		}
		return &object.Boolean{Value: match}
	}
	if name == "find" {
		return None()
	}
	return &object.Boolean{Value: !stopOn}
}
