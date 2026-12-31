package dependent

import (
	"monkey-go/src/engine"
	"monkey-go/src/verify"
	"testing"
)

// Measure construction separately from actual discharge. Both refinement
// queries use the same checked unit; each solve starts its own Z3 process.
func BenchmarkLengthChecks(b *testing.B) {
	defs, main := workload(Literal{-1, 2}, Literal{0, 4})
	source := erase(b, defs, main)
	b.Run("erased", func(b *testing.B) {
		for b.Loop() {
			checkMonkey(b, source)
		}
	})
	b.Run("indicesAndErasure", func(b *testing.B) {
		for b.Loop() {
			erase(b, defs, main)
		}
	})
	b.Run("dependent", func(b *testing.B) {
		for b.Loop() {
			checkMonkey(b, erase(b, defs, main))
		}
	})
	b.Run("refinementBuild", func(b *testing.B) {
		for b.Loop() {
			queries(b, source, appendQuery, filterQuery)
		}
	})
	b.Run("refinementProof", func(b *testing.B) {
		for b.Loop() {
			qs := queries(b, source, appendQuery, filterQuery)
			solve(b, qs[0], verify.Verified)
			solve(b, qs[1], verify.Verified)
		}
	})
}

func checkMonkey(b *testing.B, source string) {
	b.Helper()
	if d := engine.AnalyzeTypes("comparison.mk", source).Diagnostics; len(d) != 0 {
		b.Fatal(d)
	}
}
