package sequence

import (
	"testing"

	"pgregory.net/rapid"
)

func TestPositionEnumeration(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 129).Draw(t, "length")
		edge := int64(n) + 2
		i := rapid.OneOf(rapid.Int64Range(-edge, edge), rapid.Int64()).Draw(t, "index")
		values := rapid.SliceOfN(rapid.Int64(), n, n).Draw(t, "values")
		want, expected, present := enumerateLookup(values, i)
		if got, ok := Position(n, i); got != want || ok != present {
			t.Fatalf("Position(%d,%d) = (%d,%t), want (%d,%t)", n, i, got, ok, want, present)
		}
		if value, found := At(values, i); value != expected || found != present {
			t.Fatalf("At(%v,%d) = (%d,%t), want (%d,%t)", values, i, value, found, expected, present)
		}
	})
}

// Enumerate both valid spellings without normalizing or negating the input.
func enumerateLookup(values []int64, i int64) (int, int64, bool) {
	for p, value := range values {
		if i == int64(p) || i == int64(p-len(values)) {
			return p, value, true
		}
	}
	return 0, 0, false
}
