package builtin

import (
	"math"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
)

const denseLogicalLimit = sequence.MaxDenseElements

func DenseRank(args ...object.Object) object.Object {
	return unary("rank", args, func(value object.Object) object.Object {
		switch v := value.(type) {
		case *object.Array:
			return &object.Integer{Value: 1}
		case *object.Matrix:
			return &object.Integer{Value: 2}
		case *object.Tensor:
			return &object.Integer{Value: int64(len(v.Shape()))}
		default:
			return runtimeError("rank requires Array, Matrix or Tensor")
		}
	})
}

func DenseSliceAxis(args ...object.Object) object.Object {
	if len(args) != 4 {
		return runtimeError("sliceAxis requires axis, start and stop")
	}
	axis, start, stop, ok := sliceAxisArguments(args[1:])
	if !ok {
		return runtimeError("sliceAxis requires integer axis and bounds")
	}
	return sliceSequenceAxis(args[0], axis, start, stop)
}

func sliceSequenceAxis(value object.Object, axis, start, stop int64) object.Object {
	switch v := value.(type) {
	case *object.Array:
		if axis == 0 || axis == -1 {
			return v.Slice(start, stop)
		}
	case *object.Matrix:
		return sliceAxisResult(v.SliceAxis(axis, start, stop))
	case *object.Tensor:
		return sliceAxisResult(v.SliceAxis(axis, start, stop))
	default:
		return runtimeError("sliceAxis requires Matrix or Tensor")
	}
	return runtimeError("sliceAxis axis out of range")
}

func sliceAxisResult[T object.Object](value T, ok bool) object.Object {
	if !ok {
		return runtimeError("sliceAxis axis out of range")
	}
	return value
}

func sliceAxisArguments(args []object.Object) (int64, int64, int64, bool) {
	values := [3]int64{}
	for i, v := range args {
		n, ok := v.(*object.Integer)
		if !ok {
			return 0, 0, 0, false
		}
		values[i] = n.Value
	}
	return values[0], values[1], values[2], true
}

func TensorBroadcastTo(args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("broadcastTo requires Tensor and shape")
	}
	t, ok := sequenceTensor(args[0])
	if !ok {
		return runtimeError("broadcastTo requires Tensor")
	}
	coords, ok := integerCoordinates(args[1])
	if !ok {
		return runtimeError("shape must be an array of integers")
	}
	shape, ok := validDenseShape(coords)
	if !ok {
		return Err(&object.String{Value: sequence.InvalidDimension})
	}
	out, ok := t.BroadcastTo(shape, denseLogicalLimit)
	if !ok {
		return Err(&object.String{Value: sequence.InvalidBroadcast})
	}
	return Ok(out)
}

func validDenseShape(coords []int64) ([]int, bool) {
	shape := make([]int, len(coords))
	for i, n := range coords {
		if n < 0 || n > int64(math.MaxInt) {
			return nil, false
		}
		shape[i] = int(n)
	}
	return shape, true
}

func DenseSize(args ...object.Object) object.Object {
	return unary("size", args, func(value object.Object) object.Object {
		switch v := value.(type) {
		case *object.Array:
			return &object.Integer{Value: int64(v.Len())}
		case *object.Matrix:
			rows, columns := v.Shape()
			return &object.Integer{Value: int64(rows) * int64(columns)}
		case *object.Tensor:
			return &object.Integer{Value: int64(v.Len())}
		default:
			return runtimeError("size requires Array, Matrix or Tensor")
		}
	})
}
