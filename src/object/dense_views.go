package object

import (
	"monkey-go/src/sequence"
	"slices"
)

// A permutation is a bijection of existing axes. Negative axes count from
// the end; every axis must occur exactly once.
func (s denseStorage) permute(axes []int64) (denseStorage, bool) {
	if len(axes) != len(s.shape) {
		return denseStorage{}, false
	}
	out := s
	out.shape = make([]int, len(axes))
	out.strides = make([]int, len(axes))
	seen := make([]bool, len(axes))
	for i, axis := range axes {
		j, ok := sequence.Position(len(axes), axis)
		if !ok || seen[j] {
			return denseStorage{}, false
		}
		seen[j] = true
		out.shape[i], out.strides[i] = s.shape[j], s.strides[j]
	}
	return out, true
}

// Slice one axis with the same clipped, signed half-open interval as
// Array/String. Copy a small selection rather than retaining a large base.
func (s denseStorage) sliceAxis(axis, start, stop int64) (denseStorage, bool) {
	i, ok := sequence.Position(len(s.shape), axis)
	if !ok {
		return denseStorage{}, false
	}
	lo, hi := sequence.SliceBounds(s.shape[i], start, stop)
	out := s
	out.shape = slices.Clone(s.shape)
	out.shape[i] = hi - lo
	out.size, _ = shapeSize(out.shape) // cannot exceed the original size
	if out.size == 0 {
		return emptyDense(out.shape), true
	}
	out.offset += lo * s.strides[i]
	return out.compactSelection(), true
}

// Window clips both dimensions before compacting, so a small rectangle
// never requires materializing the intermediate strip. Preserve strides
// when the receiver is itself a transpose or a slice.
func (m *Matrix) Window(rowStart, rowStop, colStart, colStop int64) *Matrix {
	rows, cols := m.Shape()
	r0, r1 := sequence.SliceBounds(rows, rowStart, rowStop)
	c0, c1 := sequence.SliceBounds(cols, colStart, colStop)
	out := m.storage
	out.shape = []int{r1 - r0, c1 - c0}
	out.size = out.shape[0] * out.shape[1] // bounded by the original size
	if out.size == 0 {
		return &Matrix{emptyDense(out.shape)}
	}
	out.offset += r0*out.strides[0] + c0*out.strides[1]
	return &Matrix{out.compactSelection()}
}

func emptyDense(shape []int) denseStorage {
	return denseStorage{shape: shape, strides: make([]int, len(shape))}
}

func (s denseStorage) compactSelection() denseStorage {
	length := s.backingLen()
	if s.size >= length-length/2 {
		return s
	}
	return denseStorage{shape: s.shape, strides: rowMajorStrides(s.shape, s.size),
		size: s.size, data: s.materialize()}
}

// Broadcasting is explicit, aligns trailing dimensions, and permits
// changing a singleton dimension to any nonnegative size (including 0).
// Zero strides repeat values without repeating the backing slots.
func (s denseStorage) broadcastTo(shape []int, limit int) (denseStorage, bool) {
	if len(shape) < len(s.shape) {
		return denseStorage{}, false
	}
	size, ok := shapeSize(shape)
	if !ok || size > limit {
		return denseStorage{}, false
	}
	strides, ok := s.broadcastStrides(shape)
	if !ok {
		return denseStorage{}, false
	}
	if size == 0 {
		return emptyDense(slices.Clone(shape)), true
	}
	return denseStorage{shape: slices.Clone(shape), strides: strides,
		offset: s.offset, size: size, data: s.data, backing: s.backing, mode: s.mode}, true
}

func (s denseStorage) broadcastStrides(shape []int) ([]int, bool) {
	strides := make([]int, len(shape))
	shift := len(shape) - len(s.shape)
	for i, n := range s.shape {
		switch n {
		case shape[i+shift]:
			strides[i+shift] = s.strides[i]
		case 1:
			// Singleton axis expands with stride zero.
		default:
			return nil, false
		}
	}
	return strides, true
}
