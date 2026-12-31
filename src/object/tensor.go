package object

import (
	"fmt"
	"slices"
)

const TENSOR_OBJ ObjectType = "TENSOR"

// Tensor has a runtime rank (including rank zero) and immutable storage.
type Tensor struct{ storage denseStorage }

func NewTensor(shape []int, values []Object) (*Tensor, bool) {
	s, ok := newDense(shape, values)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}
func (t *Tensor) Type() ObjectType                  { return TENSOR_OBJ }
func (t *Tensor) Shape() []int                      { return slices.Clone(t.storage.shape) }
func (t *Tensor) At(coords ...int64) (Object, bool) { return t.storage.at(coords...) }
func (t *Tensor) With(value Object, coords ...int64) (*Tensor, bool) {
	s, ok := t.storage.with(value, coords...)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}
func (t *Tensor) Reshape(shape []int) (*Tensor, bool) {
	s, ok := t.storage.reshape(shape)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}
func (t *Tensor) Inspect() string {
	return fmt.Sprintf("Tensor(shape=%v, values=%s)", t.Shape(), (&Array{Elements: t.storage.materialize()}).Inspect())
}

// NewFilledTensor uses a single immutable numeric value for all initial
// slots. A limit is supplied by the caller before allocating the buffer.
func NewFilledTensor(shape []int, value Object, limit int) (*Tensor, bool) {
	size, ok := shapeSize(shape)
	if !ok || size > limit || !validMatrixValue(value) {
		return nil, false
	}
	// A zero stride repeats the same value. With materializes before writing.
	var data []Object
	if size > 0 {
		data = []Object{value}
	}
	return &Tensor{denseStorage{shape: slices.Clone(shape), strides: make([]int, len(shape)), size: size, data: data}}, true
}

// Len and FlatAt expose logical row-major traversal, never backing slots.
func (t *Tensor) Len() int { return t.storage.size }
func (t *Tensor) FlatAt(index int) (Object, bool) {
	if index < 0 || index >= t.storage.size {
		return nil, false
	}
	return t.storage.flat(index), true
}

func (t *Tensor) Transpose(axes []int64) (*Tensor, bool) {
	s, ok := t.storage.permute(axes)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}
func (t *Tensor) SliceAxis(axis, start, stop int64) (*Tensor, bool) {
	s, ok := t.storage.sliceAxis(axis, start, stop)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}
func (t *Tensor) BroadcastTo(shape []int, limit int) (*Tensor, bool) {
	s, ok := t.storage.broadcastTo(shape, limit)
	if !ok {
		return nil, false
	}
	return &Tensor{s}, true
}

// AsMatrix is an explicit rank check; the two value types remain distinct.
func (t *Tensor) AsMatrix() (*Matrix, bool) {
	if len(t.storage.shape) != 2 {
		return nil, false
	}
	return &Matrix{t.storage}, true
}

// DenseElementCount checks the shape product without allocating storage.
func DenseElementCount(shape []int) (int, bool) { return shapeSize(shape) }
