package evaluator

import (
	"math"
	"math/rand/v2"
	"testing"
)

const exactLimit int64 = 1<<53 - 1

type divisionPair struct{ x, y int64 }

func (p divisionPair) exact() bool {
	return p.x >= -exactLimit && p.x <= exactLimit && p.y >= -exactLimit && p.y <= exactLimit
}

// These candidates run only after the normal Monkey fault checks.
func (p divisionPair) fpQuotient() int64 { return int64(float64(p.x) / float64(p.y)) }
func (p divisionPair) guardedQuotient() int64 {
	if p.exact() {
		return p.fpQuotient()
	}
	return p.x / p.y
}
func (p divisionPair) fpRemainder() int64 { return p.x - p.fpQuotient()*p.y }
func (p divisionPair) fmaRemainder() int64 {
	return int64(-math.FMA(float64(p.fpQuotient()), float64(p.y), -float64(p.x)))
}
func (p divisionPair) guardedRemainder() int64 {
	if p.exact() {
		return p.fpRemainder()
	}
	return p.x % p.y
}

func (p divisionPair) check(t *testing.T) {
	if p.y == 0 {
		return
	}
	if p.x == math.MinInt64 && p.y == -1 {
		return
	}
	if p.guardedQuotient() != p.x/p.y || p.guardedRemainder() != p.x%p.y {
		t.Fatalf("guarded division mismatch: %v", p)
	}
	if p.exact() && p.fmaRemainder() != p.x%p.y {
		t.Fatalf("FMA remainder mismatch: %v", p)
	}
}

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
			run       func(divisionPair) int64
			exactOnly bool
		}{
			{"native", func(p divisionPair) int64 { return p.x / p.y }, false},
			{"fp", divisionPair.fpQuotient, true},
			{"guarded", divisionPair.guardedQuotient, false},
			{"rem-native", func(p divisionPair) int64 { return p.x % p.y }, false},
			{"rem-fp", divisionPair.fpRemainder, true},
			{"rem-fma", divisionPair.fmaRemainder, true},
			{"rem-guarded", divisionPair.guardedRemainder, false},
		} {
			if dist == "mixed" && op.exactOnly {
				continue
			}
			b.Run(dist+"/"+op.name, func(b *testing.B) {
				i := 0
				for b.Loop() {
					pair := pairs[i&4095]
					op.run(pair)
					i++
				}
			})
		}
	}
}
