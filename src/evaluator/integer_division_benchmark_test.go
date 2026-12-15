package evaluator

import (
	"math"
	"math/rand/v2"
	"testing"
)

const exactLimit int64 = 1<<53 - 1

func exactOperands(x, y int64) bool {
	return x >= -exactLimit && x <= exactLimit && y >= -exactLimit && y <= exactLimit
}

// These candidates run only after the normal Monkey fault checks.
func fpQuotient(x, y int64) int64 { return int64(float64(x) / float64(y)) }
func guardedQuotient(x, y int64) int64 {
	if exactOperands(x, y) {
		return fpQuotient(x, y)
	}
	return x / y
}
func fpRemainder(x, y int64) int64 { return x - fpQuotient(x, y)*y }
func fmaRemainder(x, y int64) int64 {
	return int64(-math.FMA(float64(fpQuotient(x, y)), float64(y), -float64(x)))
}
func guardedRemainder(x, y int64) int64 {
	if exactOperands(x, y) {
		return fpRemainder(x, y)
	}
	return x % y
}

func checkDivisionCandidates(t *testing.T, x, y int64) {
	if y == 0 {
		return
	}
	if x == math.MinInt64 && y == -1 {
		return
	}
	if guardedQuotient(x, y) != x/y || guardedRemainder(x, y) != x%y {
		t.Fatalf("guarded division mismatch for %d and %d", x, y)
	}
	if exactOperands(x, y) && fmaRemainder(x, y) != x%y {
		t.Fatalf("FMA remainder mismatch for %d and %d", x, y)
	}
}

type divisionPair struct{ x, y int64 }

func divisionPairFor(rng *rand.Rand, distribution string, i int) divisionPair {
	x := rng.Int64N(2*exactLimit+1) - exactLimit
	y := rng.Int64N(100000) + 1
	if i%2 == 1 {
		y = -y
	}
	switch distribution {
	case "wide":
		y = rng.Int64N(2*exactLimit+1) - exactLimit
		if y == 0 {
			y = 1
		}
	case "mixed":
		if rng.IntN(2) == 0 {
			x = int64(rng.Uint64())
		}
	}
	return divisionPair{x, y}
}

func divisionInputs(distribution string) []divisionPair {
	rng := rand.New(rand.NewPCG(235, 273))
	pairs := make([]divisionPair, 4096)
	for i := range pairs {
		pairs[i] = divisionPairFor(rng, distribution, i)
	}
	return pairs
}

func BenchmarkIntegerDivision(b *testing.B) {
	for _, dist := range []string{"small-divisor", "wide", "mixed"} {
		pairs := divisionInputs(dist)
		for _, op := range []struct {
			name      string
			run       func(int64, int64) int64
			exactOnly bool
		}{
			{"native", func(x, y int64) int64 { return x / y }, false},
			{"fp", fpQuotient, true},
			{"guarded", guardedQuotient, false},
			{"rem-native", func(x, y int64) int64 { return x % y }, false},
			{"rem-fp", fpRemainder, true},
			{"rem-fma", fmaRemainder, true},
			{"rem-guarded", guardedRemainder, false},
		} {
			if dist == "mixed" && op.exactOnly {
				continue
			}
			b.Run(dist+"/"+op.name, func(b *testing.B) {
				i := 0
				for b.Loop() {
					pair := pairs[i&4095]
					op.run(pair.x, pair.y)
					i++
				}
			})
		}
	}
}
