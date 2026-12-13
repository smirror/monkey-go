package builtin

import (
	"monkey-go/src/object"
	"monkey-go/src/sequence"
)

// ArrayIndex returns Some(value) or None. Negative indices count from the end.
func ArrayIndex(array *object.Array, index object.Object) object.Object {
	integer, ok := index.(*object.Integer)
	if !ok { return runtimeError("array index must be INTEGER, got %s", index.Type()) }
	return arrayAt(array, integer.Value)
}

func arrayAt(array *object.Array, index int64) object.Object {
	value, present := array.At(index)
	if !present { return &object.Option{} }
	return presentElement(value)
}

func sequenceAt(elements []object.Object, index int64) object.Object {
	value, present := sequence.At(elements, index)
	if !present {
		return &object.Option{}
	}
	return presentElement(value)
}

// HashIndex uses actual key equality/lookup semantics, not positional indexing.
func HashIndex(hash *object.HashMap, index object.Object) object.Object {
	key, ok := index.(object.Hashable)
	if !ok {
		return runtimeError("unusable as hash key: %s", index.Type())
	}
	pair, found := hash.Pairs[key.HashKey()]
	if !found {
		return &object.Option{}
	}
	return presentElement(pair.Value)
}

// Legacy Go hosts can still create containers with Null or nil payloads.
// These are not absence; Unit is an ordinary present value.
func presentElement(value object.Object) object.Object {
	option, ok := object.NewSome(value)
	if !ok {
		return runtimeError("collection lookup found a legacy null or nil payload; store an explicit Option or non-null value")
	}
	return option
}

// Index returns the found value directly or None when the position or key
// is absent. It removes only the lookup's outer Option, never a stored Option.
func Index(collection, index object.Object) object.Object {
	result := lookup(collection, index)
	if option, ok := result.(*object.Option); ok {
		if value, present := option.Get(); present {
			return value
		}
	}
	return result
}

// Get provides an explicitly optional lookup, distinguishing a stored None
// from an absent position or key.
func Get(args ...object.Object) object.Object {
	if len(args) >= 2 {
		switch v := args[0].(type) {
		case *object.Array:
			return arrayGet(v, args[1:])
		case *object.Matrix:
			return matrixGet(v, args[1:])
		case *object.Tensor:
			return tensorGet(v, args[1:])
		}
	}
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `get`. got=%d, want=2", len(args))
	}
	return lookup(args[0], args[1])
}

func lookup(collection, index object.Object) object.Object {
	switch value := collection.(type) {
	case *object.Array:
		return ArrayIndex(value, index)
	case *object.Tuple:
		return tupleIndex(value, index)
	case *object.Matrix:
		return runtimeError("matrix subscript requires exactly two coordinates")
	case *object.HashMap:
		return HashIndex(value, index)
	case *object.String:
		return StringIndex(value, index)
	default:
		return runtimeError("index operator not supported: %s", collection.Type())
	}
}

func arrayGet(array *object.Array, args []object.Object) object.Object {
	if len(args) == 1 {
		if _, vector := args[0].(*object.Array); !vector {
			return ArrayIndex(array,args[0])
		}
	}
	return sequenceGet(args, 1, func(coords []int64) (object.Object, bool) {
		return array.At(coords[0])
	})
}
