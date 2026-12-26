package builtin

import (
	"maps"
	"monkey-go/src/object"
)

func hashKey(value object.Object) (object.HashKey, *object.Error) {
	if value == nil {
		return object.HashKey{}, runtimeError("missing hash key")
	}
	key, ok := value.(object.Hashable)
	if !ok {
		return object.HashKey{}, runtimeError("unusable as hash key: %s", value.Type())
	}
	return key.HashKey(), nil
}

func hashContains(table *object.HashMap, index object.Object) object.Object {
	key, err := hashKey(index)
	if err != nil {
		return err
	}
	_, found := table.Pairs[key]
	return &object.Boolean{Value: found}
}

// Remove leaves the source intact. A missing key requires no copy.
func Remove(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `remove`. got=%d, want=2", len(args))
	}
	table, ok := args[0].(*object.HashMap)
	if !ok {
		return runtimeError("remove requires HashMap")
	}
	key, err := hashKey(args[1])
	if err != nil {
		return err
	}
	if _, found := table.Pairs[key]; !found {
		return table
	}
	out := maps.Clone(table.Pairs)
	delete(out, key)
	return &object.HashMap{Pairs: out}
}

// Merge copies complete pairs so the right key and value win together.
func Merge(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("wrong number of arguments to `merge`. got=%d, want=2", len(args))
	}
	left, a := args[0].(*object.HashMap)
	right, b := args[1].(*object.HashMap)
	if !a || !b {
		return runtimeError("merge requires two HashMaps")
	}
	if len(right.Pairs) == 0 || left == right {
		return left
	}
	if len(left.Pairs) == 0 {
		return right
	}
	out := make(map[object.HashKey]object.HashPair, len(left.Pairs)+len(right.Pairs))
	maps.Copy(out, left.Pairs)
	maps.Copy(out, right.Pairs)
	return &object.HashMap{Pairs: out}
}
