package builtin

import "monkey-go/src/object"

func tupleIndex(tuple *object.Tuple, index object.Object) object.Object {
	integer, ok := index.(*object.Integer)
	if !ok {
		return runtimeError("tuple index must be INTEGER, got %s", index.Type())
	}
	return sequenceAt(tuple.Elements, integer.Value)
}
