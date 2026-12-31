package object

import (
	"monkey-go/src/sequence"
	"slices"
)

// AxisReduction enumerates independent lanes in logical output order.
// It retains only metadata and the immutable source, not copied rows.
type AxisReduction struct {
	source     denseStorage
	shape      []int
	axis, size int
}

func (t *Tensor) Reduction(axis int64, limit int) (*AxisReduction, bool) {
	i, ok := sequence.Position(len(t.storage.shape), axis)
	if !ok {
		return nil, false
	}
	shape := slices.Delete(slices.Clone(t.storage.shape), i, i+1)
	size, ok := shapeSize(shape)
	if !ok || size > limit {
		return nil, false
	}
	return &AxisReduction{source: t.storage, shape: shape, axis: i, size: size}, true
}
func (r *AxisReduction) Shape() []int { return slices.Clone(r.shape) }
func (r *AxisReduction) Len() int     { return r.size }
func (r *AxisReduction) Width() int   { return r.source.shape[r.axis] }
func (r *AxisReduction) At(lane, index int) (Object, bool) {
	if lane < 0 || lane >= r.size {
		return nil, false
	}
	if index < 0 || index >= r.Width() {
		return nil, false
	}
	offset := r.laneOffset(lane) + index*r.source.strides[r.axis]
	return r.source.backingAt(offset), true
}
func (r *AxisReduction) laneOffset(lane int) int {
	p := r.source.offset
	for axis := len(r.source.shape) - 1; axis >= 0; axis-- {
		if axis == r.axis {
			continue
		}
		n := r.source.shape[axis]
		p += (lane % n) * r.source.strides[axis]
		lane /= n
	}
	return p
}
