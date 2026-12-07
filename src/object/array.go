package object

import (
	"monkey-go/src/sequence"
	"slices"
)

// Len returns the logical number of elements.
func (a *Array) Len() int { return len(a.Elements) }

// At uses Monkey's signed indexing, including negative offsets. The boolean
// describes bounds only; legacy host-created nil/null payloads remain present.
func (a *Array) At(index int64) (Object, bool) {
	return sequence.At(a.Elements, index)
}

// CopyElements is a shallow, independent boxed snapshot for host or bulk
// operations. Explicit Ref objects and nested values keep their identities.
func (a *Array) CopyElements() []Object { return slices.Clone(a.Elements) }

// Push constructs a new Array without modifying the input or its capacity.
func (a *Array) Push(value Object) *Array {
	elements := make([]Object, a.Len()+1)
	copy(elements, a.Elements)
	elements[a.Len()] = value
	return &Array{Elements: elements}
}

// With returns a replacement snapshot. An invalid index returns the original
// array and false. Source-level validation of replacement values is unchanged.
func (a *Array) With(index int64, value Object) (*Array, bool) {
	position, ok := sequence.Position(a.Len(), index)
	if !ok { return a, false }
	elements := a.CopyElements()
	elements[position] = value
	return &Array{Elements: elements}, true
}

// Tail returns a fresh array, including an empty array for an empty input.
func (a *Array) Tail() *Array {
	if a.Len() == 0 { return &Array{} }
	elements := make([]Object, a.Len()-1)
	copy(elements, a.Elements[1:])
	return &Array{Elements: elements}
}
