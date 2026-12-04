// Package sequence provides the shared fixed-length positional lookup
// contract for checked types and runtime values.
package sequence

// Position normalizes a possibly negative index without negating MinInt64.
func Position(length int, index int64) (int, bool) {
	if index < 0 {
		index += int64(length)
	}
	if index >= 0 && index < int64(length) {
		return int(index), true
	}
	return 0, false
}

// At retrieves a value using Python-style negative indices. A missing
// position is distinct from a present zero value.
func At[T any](elements []T, index int64) (T, bool) {
	position, ok := Position(len(elements), index)
	if ok {
		return elements[position], true
	}
	var zero T
	return zero, false
}
