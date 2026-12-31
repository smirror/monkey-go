package object

import (
	"monkey-go/src/arraystore"
	"monkey-go/src/fixedint"
	"monkey-go/src/types"
	"slices"
)

// ArrayStorageMode is an experimental, session-local policy. The zero
// value uses the original public boxed Elements slice.
type ArrayStorageMode uint8

const (
	BoxedArrays ArrayStorageMode = iota
	ChunkedArrays
	PackedArrays
	// AdaptiveArrays starts boxed and promotes a repeatedly updated
	// sufficiently large snapshot. It remains an explicit experiment.
	AdaptiveArrays
)

// NewArrayWithStorage copies element slots for a host-supplied array.
// Experimental arrays require accessors; Elements may be nil.
func NewArrayWithStorage(values []Object, mode ArrayStorageMode) *Array {
	if mode == BoxedArrays || mode == AdaptiveArrays {
		return newArrayWithStorage(slices.Clone(values), mode)
	}
	if mode != ChunkedArrays && mode != PackedArrays {
		return &Array{Elements: append([]Object(nil), values...)}
	}
	return newArrayWithStorage(values, mode)
}

func newArrayWithStorage(values []Object, mode ArrayStorageMode) *Array {
	if mode == AdaptiveArrays {
		return &Array{Elements: values, mode: mode}
	}
	if mode != ChunkedArrays && mode != PackedArrays {
		return &Array{Elements: values}
	}
	if mode == PackedArrays {
		if packed := newPackedStorage(values); packed != nil {
			return &Array{storage: packed, mode: mode}
		}
	}
	return &Array{storage: newBoxedStorage(values), mode: mode}
}

// Rebuild adopts an already independent slice in compatibility mode;
// experimental transforms select storage according to the original policy.
func (a *Array) Rebuild(values []Object) *Array { return newArrayWithStorage(values, a.mode) }

// Candidate policy, not a language constraint: keep small and read-only
// arrays in the original cheap boxed representation; delay promotion until
// a lineage demonstrates repeated writes. Copies share no mutable counter.
const adaptiveMinLength = 2 * arraystore.BlockSize
const adaptiveMinEdits uint8 = 3

func (a *Array) updatedBoxed(values []Object) *Array {
	if a.mode != AdaptiveArrays {
		return &Array{Elements: values}
	}
	edits := a.edits
	if edits < adaptiveMinEdits {
		edits++
	}
	if len(values) < adaptiveMinLength || edits < adaptiveMinEdits {
		return &Array{Elements: values, mode: a.mode, edits: edits}
	}
	// Promotion happens once per update lineage. Unsupported or mixed
	// payloads retain boxed identity; packing never coerces numeric types.
	if packed := newPackedStorage(values); packed != nil {
		return &Array{storage: packed, mode: a.mode}
	}
	return &Array{storage: newBoxedStorage(values), mode: a.mode}
}

func (a *Array) experimentalPush(value Object) *Array {
	if a.mode == PackedArrays && a.Len() == 0 {
		return newArrayWithStorage([]Object{value}, a.mode)
	}
	if next, ok := a.storage.Push(value); ok {
		return &Array{storage: next, mode: a.mode}
	}
	elements := a.CopyElements()
	elements = append(elements, value)
	return &Array{storage: newBoxedStorage(elements), mode: a.mode}
}

type arrayStorage interface {
	Len() int
	At(int64) (Object, bool)
	Copy() []Object
	Push(Object) (arrayStorage, bool)
	With(int64, Object) (arrayStorage, bool)
}

// hybrid retains a small contiguous representation, converting once on
// growth past one block. The threshold is an experimental policy only.
type hybrid[T any] struct {
	flat    arraystore.Flat[T]
	chunks  arraystore.Chunked[T]
	chunked bool
}

func newHybrid[T any](values []T) hybrid[T] {
	if len(values) > arraystore.BlockSize {
		return hybrid[T]{chunks: arraystore.NewChunked(values), chunked: true}
	}
	return hybrid[T]{flat: arraystore.NewFlat(values)}
}
func (a hybrid[T]) Len() int {
	if a.chunked {
		return a.chunks.Len()
	}
	return a.flat.Len()
}
func (a hybrid[T]) At(index int64) (T, bool) {
	if a.chunked {
		return a.chunks.At(index)
	}
	return a.flat.At(index)
}
func (a hybrid[T]) Copy() []T {
	if a.chunked {
		return a.chunks.Copy()
	}
	return a.flat.Copy()
}
func (a hybrid[T]) visit(visit func(T)) {
	if a.chunked {
		a.chunks.Visit(visit)
	} else {
		a.flat.Visit(visit)
	}
}
func (a hybrid[T]) Push(value T) hybrid[T] {
	if a.chunked {
		return hybrid[T]{chunks: a.chunks.Push(value), chunked: true}
	}
	if a.Len() >= arraystore.BlockSize {
		return newHybrid(append(a.flat.Copy(), value))
	}
	return hybrid[T]{flat: a.flat.Push(value)}
}
func (a hybrid[T]) With(index int64, value T) (hybrid[T], bool) {
	if a.chunked {
		next, ok := a.chunks.With(index, value)
		return hybrid[T]{chunks: next, chunked: true}, ok
	}
	next, ok := a.flat.With(index, value)
	return hybrid[T]{flat: next}, ok
}

// typedStorage provides one concrete primitive specialization or boxed
// Object slots. Boxing happens only when the runtime asks for an Object.
type typedStorage[T any] struct {
	values  hybrid[T]
	unbox   func(Object) (T, bool)
	box     func(T) Object
	copyBox func(hybrid[T], int, int) []Object
}

func (a *typedStorage[T]) Len() int { return a.values.Len() }
func (a *typedStorage[T]) At(index int64) (Object, bool) {
	value, ok := a.values.At(index)
	if !ok {
		return nil, false
	}
	return a.box(value), true
}
func (a *typedStorage[T]) Copy() []Object { return a.copyBox(a.values, 0, a.Len()) }
func (a *typedStorage[T]) copyRange(offset, length int) []Object {
	return a.copyBox(a.values, offset, length)
}
func (a *typedStorage[T]) Push(value Object) (arrayStorage, bool) {
	raw, ok := a.unbox(value)
	if !ok {
		return nil, false
	}
	return &typedStorage[T]{a.values.Push(raw), a.unbox, a.box, a.copyBox}, true
}
func (a *typedStorage[T]) With(index int64, value Object) (arrayStorage, bool) {
	raw, ok := a.unbox(value)
	if !ok {
		return nil, false
	}
	next, ok := a.values.With(index, raw)
	if !ok {
		return nil, false
	}
	return &typedStorage[T]{next, a.unbox, a.box, a.copyBox}, true
}

func newBoxedStorage(values []Object) arrayStorage {
	return &typedStorage[Object]{newHybrid(values), func(v Object) (Object, bool) { return v, true }, func(v Object) Object { return v },
		func(store hybrid[Object], offset, length int) []Object {
			// Boxed elements already have their final identities.
			if length == 0 {
				return []Object{}
			}
			if offset == 0 && length == store.Len() {
				return store.Copy()
			}
			out := make([]Object, length)
			for i := range out {
				out[i], _ = store.At(int64(offset + i))
			}
			return out
		}}
}

func tryPacked[T, B any, P interface {
	*B
	Object
}](values []Object, unbox func(Object) (T, bool), makeBox func(T) B) arrayStorage {
	raw := make([]T, len(values))
	for i, value := range values {
		converted, ok := unbox(value)
		if !ok {
			return nil
		}
		raw[i] = converted
	}
	box := func(value T) Object { out := makeBox(value); return P(&out) }
	copyBox := func(store hybrid[T], offset, length int) []Object {
		if offset == 0 && length == store.Len() {
			return bulkBox[T, B, P](store, makeBox)
		}
		return bulkBoxRange[T, B, P](store, offset, length, makeBox)
	}
	return &typedStorage[T]{newHybrid(raw), unbox, box, copyBox}
}

// Allocate at most one scalar slab per block. Each returned pointer names
// a distinct fresh box; retaining a single element can pin only one block,
// not an entire large host materialization. The interface slice is separate.
func bulkBox[T, B any, P interface {
	*B
	Object
}](store hybrid[T], makeBox func(T) B) []Object {
	return bulkBoxRange[T, B, P](store, 0, store.Len(), makeBox)
}

func bulkBoxRange[T, B any, P interface {
	*B
	Object
}](store hybrid[T], offset, length int, makeBox func(T) B) []Object {
	out := make([]Object, length)
	var slab []B
	index := 0
	visit := func(value T) {
		slot := index % arraystore.BlockSize
		if slot == 0 {
			slab = make([]B, min(arraystore.BlockSize, len(out)-index))
		}
		slab[slot] = makeBox(value)
		out[index] = P(&slab[slot])
		index++
	}
	if offset == 0 && length == store.Len() {
		store.visit(visit)
	} else {
		for i := 0; i < length; i++ {
			value, _ := store.At(int64(offset + i))
			visit(value)
		}
	}
	return out
}

func newPackedStorage(values []Object) arrayStorage {
	if len(values) == 0 {
		return nil
	}
	switch first := values[0].(type) {
	case *Integer:
		return tryPacked[int64, Integer, *Integer](values, unboxI64, func(v int64) Integer { return Integer{Value: v} })
	case *Float:
		return tryPacked[float64, Float, *Float](values, unboxF64, func(v float64) Float { return Float{Value: v} })
	case *Float32:
		return tryPacked[float32, Float32, *Float32](values, unboxF32, func(v float32) Float32 { return Float32{Value: v} })
	case *FixedInteger:
		if first != nil && types.Equal(first.Descriptor(), types.U8) {
			return tryPacked[uint8, FixedInteger, *FixedInteger](values, unboxU8, boxU8Value)
		}
	}
	return nil
}
func unboxI64(value Object) (int64, bool) {
	v, ok := value.(*Integer)
	if !ok || v == nil {
		return 0, false
	}
	return v.Value, true
}
func unboxF64(value Object) (float64, bool) {
	v, ok := value.(*Float)
	if !ok || v == nil {
		return 0, false
	}
	return v.Value, true
}
func unboxF32(value Object) (float32, bool) {
	v, ok := value.(*Float32)
	if !ok || v == nil {
		return 0, false
	}
	return v.Value, true
}
func unboxU8(value Object) (uint8, bool) {
	v, ok := value.(*FixedInteger)
	if !ok || v == nil || !types.Equal(v.Descriptor(), types.U8) {
		return 0, false
	}
	n, ok := IntegerNumber(v)
	if !ok || n < 0 || n > 255 {
		return 0, false
	}
	return uint8(n), true
}

// Every uint8 is already in the U8 domain. Preserve the exact descriptor
// without a second conversion or per-element temporary allocation.
func boxU8Value(v uint8) FixedInteger {
	return FixedInteger{value: fixedint.FromInt64(int64(v)), descriptor: types.U8}
}
