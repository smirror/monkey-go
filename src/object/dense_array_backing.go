package object

import "slices"

// A boxed public Elements slice is not shareable across the Go host
// boundary. Experimental immutable backing can be shared without copying.
func (a *Array) ToTensor() (*Tensor, bool) {
	if a.storage == nil {
		return NewTensor([]int{a.Len()}, a.Elements)
	}
	if a.Len() == 0 {
		return NewTensor([]int{0}, nil)
	}
	base, offset := sliceBase(a.storage)
	if !validDenseArrayRange(base, offset, a.Len()) {
		return nil, false
	}
	s := denseStorage{
		shape: []int{a.Len()}, strides: []int{1}, offset: offset, size: a.Len(),
		backing: base, mode: a.mode,
	}
	return &Tensor{s}, true
}

func validDenseArrayRange(base arrayStorage, offset, length int) bool {
	// The packed primitive stores cannot contain nil, legacy Null or Error.
	switch store := base.(type) {
	case *typedStorage[Object]:
		for i := 0; i < length; i++ {
			v, ok := store.values.At(int64(offset + i))
			if !ok || !validMatrixValue(v) {
				return false
			}
		}
		return true
	case *typedStorage[int64], *typedStorage[float64], *typedStorage[float32], *typedStorage[uint8]:
		return true
	}
	for i := 0; i < length; i++ {
		v, ok := base.At(int64(offset + i))
		if !ok || !validMatrixValue(v) {
			return false
		}
	}
	return true
}

func (s denseStorage) backingAt(position int) Object {
	if s.backing != nil {
		value, _ := s.backing.At(int64(position))
		return value
	}
	return s.data[position]
}

func (s denseStorage) backingLen() int {
	if s.backing != nil {
		return s.backing.Len()
	}
	return len(s.data)
}

func (s denseStorage) contiguous() bool {
	return slices.Equal(s.strides, rowMajorStrides(s.shape, s.size))
}

func (s denseStorage) updateBacking(position int, value Object) (denseStorage, bool) {
	if s.backing == nil || !s.contiguous() {
		return denseStorage{}, false
	}
	next, ok := s.backing.With(int64(position), value)
	if !ok {
		return denseStorage{}, false
	}
	s.backing = next
	return s, true
}

// AsArray checks the rank, preserving immutable backing for contiguous
// rank-one views. Noncontiguous/broadcast views materialize logical order.
func (t *Tensor) AsArray() (*Array, bool) {
	s := t.storage
	if len(s.shape) != 1 {
		return nil, false
	}
	if s.size == 0 {
		return &Array{}, true
	}
	if s.backing != nil && s.contiguous() {
		return s.backingArray(), true
	}
	return &Array{Elements: s.materialize()}, true
}

func (s denseStorage) backingArray() *Array {
	if s.offset == 0 && s.size == s.backing.Len() {
		return &Array{storage: s.backing, mode: s.mode}
	}
	// Retain only a sufficiently large view, consistent with Array.Slice.
	if s.size < s.backing.Len()-s.backing.Len()/2 {
		return newArrayWithStorage(s.materialize(), s.mode)
	}
	return &Array{storage: &arraySliceStorage{base: s.backing, offset: s.offset, length: s.size}, mode: s.mode}
}
