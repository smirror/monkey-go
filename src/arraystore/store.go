// Package arraystore contains experimental immutable sequence storage for
// #272. It is deliberately independent of Monkey's runtime object model.
// The production Array is unchanged until correctness and performance
// measurements justify integration.
package arraystore

import (
	"monkey-go/src/sequence"
	"slices"
)

// Flat is the control representation: a contiguous slice, copied on write.
// Instantiating T as a primitive removes per-element interface storage.
type Flat[T any] struct{ elements []T }

func NewFlat[T any](values []T) Flat[T] {
	return Flat[T]{elements: slices.Clone(values)}
}

func (a Flat[T]) Len() int { return len(a.elements) }

func (a Flat[T]) At(index int64) (T, bool) {
	return sequence.At(a.elements, index)
}

func (a Flat[T]) Push(value T) Flat[T] {
	out := make([]T, len(a.elements)+1)
	copy(out, a.elements)
	out[len(a.elements)] = value
	return Flat[T]{elements: out}
}

func (a Flat[T]) With(index int64, value T) (Flat[T], bool) {
	position, ok := sequence.Position(a.Len(), index)
	if !ok {
		return a, false
	}
	out := slices.Clone(a.elements)
	out[position] = value
	return Flat[T]{elements: out}, true
}

// Copy returns independent storage suitable for a host boundary. It is a
// shallow value copy: an explicitly shared reference stays shared.
func (a Flat[T]) Copy() []T { return slices.Clone(a.elements) }

// BlockSize is a fixed experimental parameter, not a source-language
// property. A directory and one touched block are copied per update.
// Untouched blocks are immutable and may safely be shared with snapshots.
const BlockSize = 64

type Chunked[T any] struct {
	length int
	blocks [][]T
}

func NewChunked[T any](values []T) Chunked[T] {
	var out Chunked[T]
	out.length = len(values)
	for start := 0; start < len(values); {
		end := start + min(BlockSize, len(values)-start)
		out.blocks = append(out.blocks, slices.Clone(values[start:end]))
		start = end
	}
	return out
}

func (a Chunked[T]) Len() int { return a.length }

func (a Chunked[T]) At(index int64) (T, bool) {
	position, ok := sequence.Position(a.length, index)
	if !ok {
		var zero T
		return zero, false
	}
	return a.blocks[position/BlockSize][position%BlockSize], true
}

func (a Chunked[T]) Push(value T) Chunked[T] {
	out := Chunked[T]{length: a.length + 1}
	if a.length%BlockSize == 0 {
		out.blocks = make([][]T, len(a.blocks)+1)
		copy(out.blocks, a.blocks)
		out.blocks[len(a.blocks)] = []T{value}
		return out
	}
	out.blocks = slices.Clone(a.blocks)
	last := len(a.blocks) - 1
	tail := make([]T, len(a.blocks[last])+1)
	copy(tail, a.blocks[last])
	tail[len(tail)-1] = value
	out.blocks[last] = tail
	return out
}

func (a Chunked[T]) With(index int64, value T) (Chunked[T], bool) {
	position, ok := sequence.Position(a.length, index)
	if !ok {
		return a, false
	}
	out := Chunked[T]{length: a.length, blocks: slices.Clone(a.blocks)}
	block := position / BlockSize
	out.blocks[block] = slices.Clone(a.blocks[block])
	out.blocks[block][position%BlockSize] = value
	return out, true
}

func (a Chunked[T]) Copy() []T {
	out := make([]T, a.length)
	offset := 0
	for _, block := range a.blocks {
		offset += copy(out[offset:], block)
	}
	return out
}

// Visit invokes the visitor in logical order, passing element values rather
// than exposing the immutable backing slice. Reference elements retain their
// ordinary shallow identity.
func (a Flat[T]) Visit(visit func(T)) {
	for _, value := range a.elements {
		visit(value)
	}
}

// Visit traverses the blocks directly; no index normalization, division,
// temporary contiguous copy or backing-slice exposure is needed.
func (a Chunked[T]) Visit(visit func(T)) {
	for _, block := range a.blocks {
		for _, value := range block {
			visit(value)
		}
	}
}
