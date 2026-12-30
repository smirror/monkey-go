package object

import (
	"math"
	"monkey-go/src/sequence"
	"slices"
)

// denseStorage is immutable after construction. Views share the buffer;
// updates materialize logical order and copy before writing.
type denseStorage struct {
	shape, strides []int
	offset, size   int
	data           []Object     // compatibility boxed backing
	backing        arrayStorage // immutable chunked/packed Array backing, mutually exclusive with data
	mode           ArrayStorageMode
}

func shapeSize(shape []int) (int, bool) {
	empty := false
	for _, n := range shape {
		if n < 0 {
			return 0, false
		}
		empty = empty || n == 0
	}
	if empty {
		return 0, true
	}
	size := 1
	for _, n := range shape {
		if size > math.MaxInt/n {
			return 0, false
		}
		size *= n
	}
	return size, true
}

func rowMajorStrides(shape []int, size int) []int {
	strides := make([]int, len(shape))
	if size == 0 {
		return strides
	}
	step := 1
	for i := len(shape) - 1; i >= 0; i-- {
		strides[i] = step
		step *= shape[i]
	}
	return strides
}

func newDense(shape []int, values []Object) (denseStorage, bool) {
	size, ok := shapeSize(shape)
	if !ok || len(values) != size {
		return denseStorage{}, false
	}
	for _, v := range values {
		if !validMatrixValue(v) {
			return denseStorage{}, false
		}
	}
	return denseStorage{shape: slices.Clone(shape), strides: rowMajorStrides(shape, size), size: size, data: slices.Clone(values)}, true
}

func (s denseStorage) position(coords []int64) (int, bool) {
	if len(coords) != len(s.shape) || s.size == 0 {
		return 0, false
	}
	p := s.offset
	for i, n := range coords {
		j, ok := sequence.Position(s.shape[i], n)
		if !ok {
			return 0, false
		}
		p += j * s.strides[i]
	}
	return p, true
}

func (s denseStorage) at(coords ...int64) (Object, bool) {
	p, ok := s.position(coords)
	if !ok {
		return nil, false
	}
	return s.backingAt(p), true
}

func (s denseStorage) flat(i int) Object {
	// A filled or broadcast scalar has only one physical position.
	if len(s.data) == 1 {
		return s.data[0]
	}
	p := s.offset
	for axis := len(s.shape) - 1; axis >= 0; axis-- {
		n := s.shape[axis]
		p += (i % n) * s.strides[axis]
		i /= n
	}
	return s.backingAt(p)
}

func (s denseStorage) materialize() []Object {
	out := make([]Object, s.size)
	for i := range out {
		out[i] = s.flat(i)
	}
	return out
}

func (s denseStorage) reshape(shape []int) (denseStorage, bool) {
	size, ok := shapeSize(shape)
	if !ok || size != s.size {
		return denseStorage{}, false
	}
	out := denseStorage{shape: slices.Clone(shape), strides: rowMajorStrides(shape, size), size: size}
	if size > 1 && len(s.data) == 1 {
		// Reshaping a repeated scalar keeps the zero-stride view.
		clear(out.strides)
		out.data = s.data
	} else if s.contiguous() {
		out.data = s.data
		out.backing = s.backing
		out.mode = s.mode
		out.offset = s.offset
	} else {
		out.data = s.materialize()
	}
	return out, true
}

func (s denseStorage) with(value Object, coords ...int64) (denseStorage, bool) {
	position, ok := s.position(coords)
	if !ok || !validMatrixValue(value) {
		return denseStorage{}, false
	}
	if updated, ok := s.updateBacking(position, value); ok {
		return updated, true
	}
	out := denseStorage{shape: s.shape, strides: rowMajorStrides(s.shape, s.size), size: s.size, data: s.materialize()}
	p, _ := out.position(coords)
	out.data[p] = value
	return out, true
}

func (c *valueComparison) dense(a, b denseStorage) (bool, error) {
	if !slices.Equal(a.shape, b.shape) || a.size != b.size {
		return false, nil
	}
	for i := 0; i < a.size; i++ {
		same, err := c.equal(a.flat(i), b.flat(i))
		if !same || err != nil {
			return same, err
		}
	}
	return true, nil
}
