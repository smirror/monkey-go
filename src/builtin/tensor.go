package builtin

import (
	"monkey-go/src/object"
	"monkey-go/src/sequence"
)

func shapeArray(shape []int) *object.Array {
	values := make([]object.Object, len(shape))
	for i, n := range shape {
		values[i] = &object.Integer{Value: int64(n)}
	}
	return &object.Array{Elements: values}
}
func MatrixTranspose(args ...object.Object) object.Object {
	if len(args) == 0 {
		return runtimeError("transpose requires a receiver")
	}
	switch v := args[0].(type) {
	case *object.Array:
		return arrayTranspose(v, args[1:])
	case *object.Matrix:
		return matrixTranspose(v, args[1:])
	case *object.Tensor:
		return tensorTranspose(v, args[1:])
	default:
		return runtimeError("transpose requires Array, Matrix or Tensor")
	}
}

func arrayTranspose(a *object.Array, args []object.Object) object.Object {
	axes, failure := transposeAxes(args)
	if failure != nil {
		return failure
	}
	if len(axes) != 1 {
		return runtimeError("invalid tensor axis permutation")
	}
	switch axes[0] {
	case 0, -1:
		return a
	default:
		return runtimeError("invalid tensor axis permutation")
	}
}

func matrixTranspose(m *object.Matrix, args []object.Object) object.Object {
	if len(args) == 0 {
		return m.Transpose()
	}
	out := tensorTranspose(m.ToTensor(), args)
	if t, ok := out.(*object.Tensor); ok {
		matrix, _ := t.AsMatrix()
		return matrix
	}
	return out
}

func transposeAxes(args []object.Object) ([]int64, object.Object) {
	if len(args) != 1 {
		return nil, runtimeError("Tensor.transpose requires one axis permutation")
	}
	axes, ok := integerCoordinates(args[0])
	if !ok {
		return nil, runtimeError("axis permutation must be an array of integers")
	}
	return axes, nil
}

func tensorTranspose(t *object.Tensor, args []object.Object) object.Object {
	axes, failure := transposeAxes(args)
	if failure != nil {
		return failure
	}
	out, ok := t.Transpose(axes)
	if !ok {
		return runtimeError("invalid tensor axis permutation")
	}
	return out
}
func integerCoordinates(value object.Object) ([]int64, bool) {
	array, ok := value.(*object.Array)
	if !ok {
		return nil, false
	}
	out := make([]int64, array.Len())
	for i := range out {
		v, _ := array.At(int64(i))
		n, ok := v.(*object.Integer)
		if !ok {
			return nil, false
		}
		out[i] = n.Value
	}
	return out, true
}
func tensorGet(t *object.Tensor, args []object.Object) object.Object {
	return sequenceGet(args, len(t.Shape()), func(coords []int64) (object.Object, bool) { return t.At(coords...) })
}
func TensorReshape(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("reshape requires a Tensor and a shape")
	}
	t, ok := sequenceTensor(args[0])
	if !ok {
		return runtimeError("reshape requires TENSOR")
	}
	dimensions, ok := integerCoordinates(args[1])
	if !ok {
		return runtimeError("shape must be an array of integers")
	}
	shape, ok := validDenseShape(dimensions)
	if !ok {
		return Err(&object.String{Value: sequence.InvalidDimension})
	}
	view, ok := t.Reshape(shape)
	if !ok {
		return Err(&object.String{Value: sequence.InvalidReshape})
	}
	return Ok(view)
}

func sequenceTensor(value object.Object) (*object.Tensor, bool) {
	switch v := value.(type) {
	case *object.Array:
		return v.ToTensor()
	case *object.Matrix:
		return v.ToTensor(), true
	case *object.Tensor:
		return v, true
	default:
		return nil, false
	}
}
