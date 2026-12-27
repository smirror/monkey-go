package vm

import (
	"monkey-go/src/builtin"
	"monkey-go/src/bytecode"
	"monkey-go/src/evaluator"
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

func (m *machine) collectionResult(name string,args []object.Object)object.Object{
	switch name {
	case "Iterator.unfold":
		return builtin.Unfold(m.resolveCallback,args...)
	case "map","filter","flatMap":
		return m.transformCollection(name,args)
	case "mapErr":
		return builtin.MapErr(m.resolveCallback,args...)
	case "fold":
		return builtin.Fold(m.resolveCallback,args...)
	case "find":
		return builtin.Find(m.resolveCallback,args...)
	case "any":
		return builtin.Any(m.resolveCallback,args...)
	case "all":
		return builtin.All(m.resolveCallback,args...)
	case "use":
		return builtin.StreamUse(m.resolveCallback,args...)
	case "sort":
		return builtin.Sort(m.resolveCallback,args...)
	case "andThen":
		return builtin.AndThen(m.resolveCallback,args...)
	case "orElse":
		return builtin.OrElse(m.resolveCallback,args...)
	default:
		return collectionValue(name,args)
	}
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

func (m *machine) transformIterator(name string,plan *object.IteratorPlan,fn object.Object)object.Object{
	call,failure:=m.resolveCallback(fn,1)
	if failure!=nil {return failure}
	return plan.Transform(func(value object.Object)(object.Object,bool){
		result:=call(value)
		if _,failed:=result.(*object.Error);failed {return result,true}
		if name=="map" {return result,true}
		flag,ok:=result.(*object.Boolean)
		if !ok {return invalid("filter callback must return Bool"),true}
		return value,flag.Value
	})
}

func matrixSliceValue(args []object.Object) object.Object {
	var bounds [4]int64
	for i, arg := range args[1:] {
		n, ok := arg.(*object.Integer)
		if !ok { return invalid("slice endpoint must be i64") }
		bounds[i] = n.Value
	}
	matrix, ok := args[0].(*object.Matrix)
	if !ok { return invalid("two-axis slice requires Matrix") }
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
	if name == "map" {
		return builtin.Map(m.resolveCallback, args...)
	}
	return builtin.Filter(m.resolveCallback, args...)
}
