package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/evaluator"
	"monkey-go/src/methods"
	"monkey-go/src/object"
)

func (m *machine) collectionMember(operand uint32) *object.Error {
	spec, ok := bytecode.CollectionMemberSpec(operand)
	if !ok {
		return invalid("unknown collection member")
	}
	values, failure := m.take(spec.Arity)
	if failure != nil {
		return failure
	}
	// Only synchronous operations that neither retain arguments nor invoke
	// Monkey code may borrow popped operands. Even collect can run callbacks.
	switch spec.Name {
	case "len", "get", "push", "unwrapOr", "split":
		result := collectionValue(spec.Name, values)
		clear(values)
		return m.push(result)
	}
	args := append([]object.Object(nil), values...)
	clear(values)
	return m.push(m.collectionResult(spec.Name, args))
}

var callbackMembers = map[string]func(builtin.ResolveCallback, ...object.Object) object.Object{
	"Iterator.unfold": builtin.Unfold,
	"mapErr":          builtin.MapErr,
	"fold":            builtin.Fold,
	"find":            builtin.Find,
	"any":             builtin.Any,
	"all":             builtin.All,
	"use":             builtin.StreamUse,
	"sort":            builtin.Sort,
	"andThen":         builtin.AndThen,
	"orElse":          builtin.OrElse,
}

func (m *machine) collectionResult(name string, args []object.Object) object.Object {
	switch name {
	case methods.Map, methods.Filter, "flatMap":
		return m.transformCollection(name, args)
	}
	if invoke := callbackMembers[name]; invoke != nil {
		return invoke(m.resolveCallback, args...)
	}
	return collectionValue(name, args)
}

func collectionValue(name string, args []object.Object) object.Object {
	if name == "matrixSlice" {
		return matrixSliceValue(args)
	}
	if name == "slice" {
		return sliceValue(args)
	}
	fn, ok := evaluator.LookupCollectionBuiltin(name)
	if !ok {
		return invalid("compiled collection member unavailable")
	}
	return fn.Fn(args...)
}

func (m *machine) transformIterator(name string, plan *object.IteratorPlan, fn object.Object) object.Object {
	call, failure := m.resolveCallback(fn, 1)
	if failure != nil {
		return failure
	}
	return plan.Transform(func(value object.Object) (object.Object, bool) {
		result := call(value)
		if _, failed := result.(*object.Error); failed {
			return result, true
		}
		if name == methods.Map {
			return result, true
		}
		flag, ok := result.(*object.Boolean)
		if !ok {
			return invalid("filter callback must return Bool"), true
		}
		return value, flag.Value
	})
}

func matrixSliceValue(args []object.Object) object.Object {
	var bounds [4]int64
	for i, arg := range args[1:] {
		n, ok := arg.(*object.Integer)
		if !ok {
			return invalid("slice endpoint must be i64")
		}
		bounds[i] = n.Value
	}
	matrix, ok := args[0].(*object.Matrix)
	if !ok {
		return invalid("two-axis slice requires Matrix")
	}
	return matrix.Window(bounds[0], bounds[1], bounds[2], bounds[3])
}

func sliceValue(args []object.Object) object.Object {
	start, a := args[1].(*object.Integer)
	stop, b := args[2].(*object.Integer)
	if !a || !b {
		return invalid("slice endpoint must be i64")
	}
	return evaluator.ApplySlice(args[0], start.Value, stop.Value)
}

func (m *machine) transformCollection(name string, args []object.Object) object.Object {
	if name == "flatMap" {
		return builtin.FlatMap(m.resolveCallback, args...)
	}
	if plan, ok := args[0].(*object.IteratorPlan); ok {
		return m.transformIterator(name, plan, args[1])
	}
	if name == methods.Map {
		return builtin.Map(m.resolveCallback, args...)
	}
	return builtin.Filter(m.resolveCallback, args...)
}
