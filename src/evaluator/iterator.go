package evaluator

import (
	"unicode/utf8"

	"monkey-go/src/builtin"
	"monkey-go/src/object"
)

func init() {
	builtins["iter"] = &object.Builtin{Fn: iteratorStart}
	builtins["take"] = &object.Builtin{Fn: iteratorTake}
	builtins["collect"] = &object.Builtin{Fn: iteratorCollect}
}

func iteratorStart(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("iter requires one receiver")
	}
	switch source := args[0].(type) {
	case *object.Array:
		return object.NewIteratorPlan(source)
	case *object.Range:
		return object.NewIteratorPlan(source)
	case *object.String:
		return object.NewIteratorPlan(stringUnits(source.Value))
	default:
		return newError("iter requires Array, Range or String")
	}
}

// Wrap only explicit .iter() calls. Bare strings are not for-in sources.
type stringUnits string

func (s stringUnits) Iterator() object.Iterator { return &s }

func (s *stringUnits) Next() (object.Object, bool) {
	text := string(*s)
	if len(text) == 0 {
		return nil, false
	}
	_, size := utf8.DecodeRuneInString(text)
	*s = (*s)[size:]
	return &object.String{Value: text[:size]}, true
}

func isLazyIteratorReceiver(args []object.Object) bool {
	if len(args) == 0 {
		return false
	}
	_, ok := args[0].(*object.IteratorPlan)
	return ok
}
func lazyIteratorCallback(filter bool, args []object.Object) object.Object {
	if len(args) != 2 {
		return newError("iterator callback requires one function")
	}
	plan := args[0].(*object.IteratorPlan)
	fn, failure := resolveCallback(args[1], 1)
	if failure != nil {
		return failure
	}
	return plan.Transform(func(value object.Object) (object.Object, bool) {
		result := fn(value)
		if isEvaluationExit(result) {
			return result, true
		}
		if !filter {
			return result, true
		}
		flag, ok := result.(*object.Boolean)
		if !ok {
			return newError("filter callback must return Bool"), true
		}
		return value, flag.Value
	})
}

func iteratorTake(args ...object.Object) object.Object {
	if len(args) != 2 {
		return newError("take requires one count")
	}
	count, ok := args[1].(*object.Integer)
	if !ok || count.Value < 0 {
		return newError("take requires a nonnegative i64")
	}
	if stream, ok := args[0].(*builtin.Stream); ok {
		return stream.Take(count.Value)
	}
	plan, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return newError("take requires Iterator or Stream")
	}
	return plan.Take(count.Value)
}

func iteratorCollect(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("collect requires one receiver")
	}
	if stream, ok := args[0].(*builtin.Stream); ok {
		return stream.Collect()
	}
	plan, ok := args[0].(*object.IteratorPlan)
	if !ok {
		return newError("collect requires Iterator or Stream")
	}
	var values []object.Object
	cursor := plan.Iterator()
	if n := object.IteratorCapacity(cursor); n > 0 {
		values = make([]object.Object, 0, n)
	}
	for {
		value, more := cursor.Next()
		if !more {
			return &object.Array{Elements: values}
		}
		if isEvaluationExit(value) {
			return value
		}
		values = append(values, value)
	}
}
