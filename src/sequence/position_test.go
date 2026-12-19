package sequence

import (
	"testing"

	"pgregory.net/rapid"
)

// Enumerate the two spellings of each valid position, without normalizing
// a negative index or negating MinInt64.
func TestPositionEnumeration(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 64).Draw(t, "length")
		edge := int64(n) + 2
		i := rapid.OneOf(rapid.Int64Range(-edge, edge), rapid.Int64()).Draw(t, "index")
		got, ok := Position(n, i)
		want, present := 0, false
		for p := range n {
			if i == int64(p) || i == int64(p-n) {
				want, present = p, true
			}
		}
		if ok != present || got != want {
			t.Fatalf("Position(%d,%d) = (%d,%t), want (%d,%t)", n, i, got, ok, want, present)
		}
	})
}
