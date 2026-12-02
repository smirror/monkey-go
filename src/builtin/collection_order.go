package builtin

import (
	"cmp"
	"maps"
	"monkey-go/src/object"
	"slices"
)

func Reverse(args ...object.Object) object.Object {
	return arrayUnary("reverse", args, reverseArray)
}

func reverseArray(array *object.Array) object.Object {
	elements := slices.Clone(array.Elements)
	slices.Reverse(elements)
	return &object.Array{Elements: elements}
}

func Keys(args ...object.Object) object.Object {
	return hashProjection("keys", args, func(pair object.HashPair) object.Object {
		return pair.Key
	})
}

func Values(args ...object.Object) object.Object {
	return hashProjection("values", args, func(pair object.HashPair) object.Object {
		return pair.Value
	})
}

func hashProjection(name string, args []object.Object, project func(object.HashPair) object.Object) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		hash, ok := value.(*object.HashMap)
		if !ok {
			return runtimeError("argument to `%s` must be HASHMAP, got %s", name, value.Type())
		}
		return projectHash(hash, project)
	})
}

func projectHash(hash *object.HashMap, project func(object.HashPair) object.Object) object.Object {
	order := slices.SortedFunc(maps.Keys(hash.Pairs), func(left, right object.HashKey) int {
		return compareHashKeys(hash, left, right)
	})
	elements := make([]object.Object, len(order))
	for i, key := range order {
		elements[i] = project(hash.Pairs[key])
	}
	return &object.Array{Elements: elements}
}

// Canonical key order is BOOLEAN, INTEGER, STRING; compare actual signed
// integers and actual string contents rather than string hash codes.
func compareHashKeys(hash *object.HashMap, left, right object.HashKey) int {
	if order := cmp.Compare(left.Type, right.Type); order != 0 {
		return order
	}
	switch left.Type {
	case object.INTEGER_OBJ:
		return cmp.Compare(int64(left.Value), int64(right.Value))
	case object.STRING_OBJ:
		return cmp.Compare(hash.Pairs[left].Key.Inspect(), hash.Pairs[right].Key.Inspect())
	default:
		return cmp.Compare(left.Value, right.Value)
	}
}
