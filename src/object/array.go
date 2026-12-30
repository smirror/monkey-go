package object

import (
	"monkey-go/src/sequence"
	"slices"
)

// Len returns the logical number of elements.
func (a *Array) Len() int {
	if a.storage != nil {
		return a.storage.Len()
	}
	return len(a.Elements)
}

// At uses Monkey's signed indexing, including negative offsets. The boolean
// describes bounds only; legacy host-created nil/null payloads remain present.
func (a *Array) At(index int64) (Object, bool) {
	if a.storage != nil {
		return a.storage.At(index)
	}
	return sequence.At(a.Elements, index)
}

// CopyElements is a shallow, independent boxed snapshot for host or bulk
// operations. Nested values and captured closures remain shared.
func (a *Array) CopyElements() []Object {
	if a.storage != nil {
		return a.storage.Copy()
	}
	return slices.Clone(a.Elements)
}

// Push constructs a new Array without modifying the input or its capacity.
func (a *Array) Push(value Object) *Array {
	if a.storage != nil {
		return a.experimentalPush(value)
	}
	elements := make([]Object, a.Len()+1)
	copy(elements, a.Elements)
	elements[a.Len()] = value
	return a.updatedBoxed(elements)
}

// With returns a replacement snapshot. An invalid index returns the original
// array and false. Source-level validation of replacement values is unchanged.
func (a *Array) With(index int64, value Object) (*Array, bool) {
	position, ok := sequence.Position(a.Len(), index)
	if !ok {
		return a, false
	}
	if a.storage != nil {
		if next, ok := a.storage.With(int64(position), value); ok {
			return &Array{storage: next, mode: a.mode}, true
		}
		// Different numeric type or nonnumeric value: preserve the value
		// without coercion and fall back to ordinary boxed chunk storage.
		elements := a.CopyElements()
		elements[position] = value
		return &Array{storage: newBoxedStorage(elements), mode: a.mode}, true
	}
	elements := a.CopyElements()
	elements[position] = value
	return a.updatedBoxed(elements), true
}

// Tail returns a fresh array, including an empty array for an empty input.
func (a *Array) Tail() *Array {
	if a.Len() == 0 {
		return a.Rebuild(nil)
	}
	if a.storage != nil {
		return a.Slice(1, int64(a.Len()))
	}
	elements := make([]Object, a.Len()-1)
	copy(elements, a.Elements[1:])
	return a.Rebuild(elements)
}
