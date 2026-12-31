package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

type sequenceMetadata struct {
	rank, shape, data string
	dataType          *types.Type
}

// Matrix data is already in logical row-major order in the SMT layout.
// Array flatten is identity, even when its elements are themselves arrays.
func (e *encoder) sequenceLayout(receiver term) sequenceMetadata {
	if receiver.typ.Kind() == types.Array {
		return sequenceMetadata{"1", app("seq.unit", app("seq.len", receiver.value)), receiver.value, receiver.typ}
	}
	l := e.layouts[receiver.typ.ID()]
	if receiver.typ.Kind() == types.Tensor {
		shape := l.field(0, 0, receiver.value)
		return sequenceMetadata{app("seq.len", shape), shape, l.field(0, 1, receiver.value), l.variants[0][1]}
	}
	rows, cols := l.field(0, 0, receiver.value), l.field(0, 1, receiver.value)
	return sequenceMetadata{"2", app("seq.++", app("seq.unit", rows), app("seq.unit", cols)), l.field(0, 2, receiver.value), l.variants[0][2]}
}

func (e *encoder) sequenceMetadata(n *ast.CallExpression, name string, receiver term, t *types.Type) (term, error) {
	if len(n.Arguments) != 0 {
		return term{}, unsupported(n, "unsupported sequence method arity")
	}
	layout := e.sequenceLayout(receiver)
	value, expected := layout.method(name, receiver.typ)
	if !types.Equal(t, expected) || expected == nil {
		return term{}, unsupported(n, "unsupported sequence method "+name)
	}
	out := e.result(t, value, receiver.safe)
	if name != "flatten" {
		return out, nil
	}
	if shape, ok := e.knownShapes[receiver.value]; ok {
		count, _ := object.DenseElementCount(shape)
		return e.shaped(out, []int{count}), nil
	}
	return out, nil
}

func (l sequenceMetadata) method(name string, receiver *types.Type) (string, *types.Type) {
	switch name {
	case "shape":
		t, _ := types.Apply(types.Array, types.I64)
		return l.shape, t
	case "rank":
		return l.rank, types.I64
	case "len":
		if receiver.Kind() != types.Array {
			return "", nil
		}
		return app("seq.len", l.data), types.I64
	case "size":
		return app("seq.len", l.data), types.I64
	case "flatten":
		return l.data, l.dataType
	default:
		return "", nil
	}
}

func (e *encoder) sequenceMethod(n *ast.CallExpression, receiver term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	switch name {
	case "get":
		return e.sequenceGetMethod(n, receiver, args, t)
	case "toArray":
		return e.nestedRows(n, receiver, t)
	case "toMatrix":
		return e.matrixFromRows(receiver, t)
	case "reshape":
		return e.reshapeMethod(n, receiver, args[0], t)
	case "transpose", "sliceAxis", "broadcastTo":
		return e.tensorView(n, receiver, args, t)
	}
	if op, _ := methods.Operation(name); methods.DenseNumeric(op) {
		return e.tensorNumeric(n, receiver, args[0], t)
	}
	if receiver.typ.Kind() == types.Array {
		return e.arrayMethod(n, receiver, args, t)
	}
	return e.sequenceMetadata(n, name, receiver, t)
}

func (e *encoder) reshapeMethod(n *ast.CallExpression, receiver, shape term, t *types.Type) (term, error) {
	out, err := e.tensorReshape(receiver, shape, t)
	if err != nil {
		return term{}, err
	}
	return e.literalShape(out, n.Arguments[0], &receiver), nil
}
