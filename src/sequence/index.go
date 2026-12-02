// Package sequence provides the shared fixed-length positional lookup
// contract for checked types and runtime values.
package sequence

// At retrieves a value using Python-style negative indices. A missing
// position is distinct from a present zero value. Adding the nonnegative
// length to a negative index cannot overflow, including MinInt64.
func At[T any](elements []T, index int64) (T, bool) {
	length := int64(len(elements))
	if index < 0 {
		index += length
	}
	if index >= 0 && index < length {
		return elements[index], true
	}
	var zero T
	return zero, false
}
