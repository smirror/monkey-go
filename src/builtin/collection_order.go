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
	elements := array.CopyElements()
	slices.Reverse(elements)
	return array.Rebuild(elements)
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

func Entries(args ...object.Object)object.Object{
	return hashProjection("entries",args,func(pair object.HashPair)object.Object{
		return &object.Tuple{Elements:[]object.Object{pair.Key,pair.Value}}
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
		// Primitive keys sort before defined keys. Independent nominal
		// identities are ordered by declaration serial, then exact value.
		if order:=cmp.Compare(left.Nominal,right.Nominal);order!=0{return order}
		l,r:=hash.Pairs[left].Key,hash.Pairs[right].Key
		if left.Nominal!=""{
			l=l.(object.DefinedValue).BaseValue()
			r=r.(object.DefinedValue).BaseValue()
		}
		// HashKey.Value is only the low word for a wide integer.
		// Compare the original values to order all signed/unsigned widths.
		return object.CompareNumbers(l,r)
	case object.STRING_OBJ:
		return cmp.Compare(hash.Pairs[left].Key.Inspect(), hash.Pairs[right].Key.Inspect())
	default:
		return cmp.Compare(left.Value, right.Value)
	}
}
