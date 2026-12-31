package object

import (
	"monkey-go/src/sequence"
	"slices"
)

// Slice creates a value snapshot, preserving the public boxed Elements
// contract. Experimental immutable storage can share a range with its base.
// Keep at least half the base to bound storage retained by a surviving view;
// copy small ranges and flatten nested views so that bound stays meaningful.
func (a *Array) Slice(start, stop int64) *Array {
	lo, hi := sequence.SliceBounds(a.Len(), start, stop)
	if lo == hi {
		return a.Rebuild(nil)
	}
	if a.storage == nil {
		return a.Rebuild(slices.Clone(a.Elements[lo:hi]))
	}
	base, offset := sliceBase(a.storage)
	n := hi - lo
	if n >= base.Len()-base.Len()/2 {
		return &Array{storage: &arraySliceStorage{base: base, offset: offset + lo, length: n}, mode: a.mode}
	}
	return a.Rebuild(copyStorageRange(base, offset+lo, n))
}

type arraySliceStorage struct {
	base           arrayStorage
	offset, length int
}

func sliceBase(storage arrayStorage) (arrayStorage, int) {
	if view, ok := storage.(*arraySliceStorage); ok {
		return view.base, view.offset
	}
	return storage, 0
}

func (s *arraySliceStorage) Len() int { return s.length }

func (s *arraySliceStorage) At(index int64) (Object, bool) {
	position, ok := sequence.Position(s.length, index)
	if !ok {
		return nil, false
	}
	return s.base.At(int64(s.offset + position))
}

func (s *arraySliceStorage) Copy() []Object {
	return copyStorageRange(s.base, s.offset, s.length)
}

func copyStorageRange(storage arrayStorage, offset, length int) []Object {
	if bulk, ok := storage.(interface{ copyRange(int, int) []Object }); ok {
		return bulk.copyRange(offset, length)
	}
	values := make([]Object, length)
	for i := range values {
		values[i], _ = storage.At(int64(offset + i))
	}
	return values
}

func (s *arraySliceStorage) With(index int64, value Object) (arrayStorage, bool) {
	position, ok := sequence.Position(s.length, index)
	if !ok {
		return nil, false
	}
	base, ok := s.base.With(int64(s.offset+position), value)
	if !ok {
		return nil, false
	}
	return &arraySliceStorage{base: base, offset: s.offset, length: s.length}, true
}

// A suffix can append directly to the immutable base. Appending elsewhere
// uses the existing Array fallback to materialize just the selected range.
func (s *arraySliceStorage) Push(value Object) (arrayStorage, bool) {
	if s.offset+s.length != s.base.Len() {
		return nil, false
	}
	base, ok := s.base.Push(value)
	if !ok {
		return nil, false
	}
	return &arraySliceStorage{base: base, offset: s.offset, length: s.length + 1}, true
}
