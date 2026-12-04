package builtin

import "monkey-go/src/object"

func Ref(args ...object.Object) object.Object {
	return unary("ref", args, newRef)
}

func newRef(value object.Object) object.Object {
	cell, ok := object.NewRef(value)
	if !ok {
		return runtimeError("ref requires a non-null value")
	}
	return cell
}

func ReadRef(args ...object.Object) object.Object {
	return unary("read_ref", args, readRef)
}

func readRef(value object.Object) object.Object {
	cell, ok := value.(*object.Ref)
	if !ok {
		return runtimeError("read_ref requires Ref")
	}
	payload, ok := cell.Read()
	if !ok {
		return runtimeError("invalid shared reference")
	}
	return payload
}

func WriteRef(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("write_ref expects 2 arguments, got %d",len(args))
	}
	cell, ok := args[0].(*object.Ref)
	if !ok {
		return runtimeError("write_ref requires Ref")
	}
	if !cell.Write(args[1]) {
		return runtimeError("invalid shared reference or null payload")
	}
	return &object.Unit{}
}
