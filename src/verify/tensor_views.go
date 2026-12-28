package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

// Use the runtime layout only to permute logical indices. Payloads remain
// symbolic, including for stride-zero broadcasts and transposed reductions.
func (e *encoder) indexTensor(src tensorInput) (*object.Tensor, error) {
	size, _ := object.DenseElementCount(src.shape)
	if err := e.reserveTensor(size); err != nil {
		return nil, err
	}
	data := make([]object.Object, size)
	for i := range data {
		data[i] = &object.Integer{Value: int64(i)}
	}
	t, _ := object.NewTensor(src.shape, data)
	return t, nil
}

func (e *encoder) tensorView(n *ast.CallExpression, receiver term, args []term, t *types.Type) (term, error) {
	if _, known := e.knownShapes[receiver.value]; !known && e.callField(n).Name.Literal == "sliceAxis" {
		return e.symbolicSlice(n, receiver, args, t)
	}
	src, err := e.tensorInput(n, receiver)
	if err != nil {
		return term{}, err
	}
	indices, err := e.indexTensor(src)
	if err != nil {
		return term{}, err
	}
	safe := receiver.safe
	for _, arg := range args {
		safe = all(safe, arg.safe)
	}
	name := e.callField(n).Name.Literal
	if name == "broadcastTo" {
		return e.broadcastProof(n, src, indices, safe)
	}
	view, ok, err := permute(n, name, indices)
	if err != nil {
		return term{}, err
	}
	if !ok {
		return term{e.placeholder(t), "false", t}, nil
	}
	return e.materializeView(t, src, view, safe)
}

func permute(n *ast.CallExpression, name string, indices *object.Tensor) (*object.Tensor, bool, error) {
	if name == "sliceAxis" {
		bounds, known := literalIndices(n.Arguments)
		if !known {
			return nil, false, unsupported(n, "sliceAxis requires literal axis and bounds")
		}
		view, ok := indices.SliceAxis(bounds[0], bounds[1], bounds[2])
		return view, ok, nil
	}
	if len(n.Arguments) == 0 {
		view, ok := indices.Transpose([]int64{1, 0})
		return view, ok, nil
	}
	axes, known := literalVector(n.Arguments[0])
	if !known {
		return nil, false, unsupported(n, "transpose requires literal axes")
	}
	view, ok := indices.Transpose(axes)
	return view, ok, nil
}

func (e *encoder) broadcastProof(n *ast.CallExpression, src tensorInput, indices *object.Tensor, safe string) (term, error) {
	t := e.nodeType(n)
	axes, known := literalVector(n.Arguments[0])
	if !known {
		return term{}, unsupported(n, "broadcastTo requires a literal shape")
	}
	shape, ok := dimensions(axes)
	if !ok {
		return e.tensorError(t, safe, sequence.InvalidDimension)
	}
	view, ok := indices.BroadcastTo(shape, sequence.MaxDenseElements)
	if !ok {
		return e.tensorError(t, safe, sequence.InvalidBroadcast)
	}
	return e.materializeView(t, src, view, safe)
}

func (e *encoder) materializeView(t *types.Type, src tensorInput, view *object.Tensor, safe string) (term, error) {
	if err := e.reserveTensor(view.Len()); err != nil {
		return term{}, err
	}
	values := make([]term, view.Len())
	for i := range values {
		index, _ := view.FlatAt(i)
		values[i] = src.at(int(index.(*object.Integer).Value))
	}
	return e.tensorOutput(t, view.Shape(), values, safe), nil
}
