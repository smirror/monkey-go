package builtin

import "monkey-go/src/object"

func tupleIndex(tuple *object.Tuple, index object.Object) object.Object {
	return positionalLookup("tuple", tuple.Elements, index)
}


func positionalLookup(kind string, elements []object.Object, index object.Object) object.Object {
	integer, ok := index.(*object.Integer)
	if !ok {
		return runtimeError("%s index must be INTEGER, got %s", kind, index.Type())
	}
	return sequenceAt(elements, integer.Value)
}
