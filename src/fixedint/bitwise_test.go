package fixedint

import (
	"math/big"
	"math/rand"
	"testing"
)

func TestBitwiseDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(412))
	for _, width := range []int{8, 16, 32, 64, 128} {
		for _, signed := range []bool{true, false} {
			checkBits(t, r, width, signed)
		}
	}
}

func bitOperands(r *rand.Rand, width int, signed bool) ([]*big.Int, *big.Int) {
	limit := new(big.Int).Lsh(big.NewInt(1), uint(width))
	mask := new(big.Int).Sub(limit, big.NewInt(1))
	offset := new(big.Int)
	if signed {
		offset.Rsh(limit, 1)
	}
	// Include endpoints and zero in every width.
	values := []*big.Int{new(big.Int).Neg(offset), new(big.Int).Sub(mask, offset), big.NewInt(0), big.NewInt(1)}
	for range 512 {
		x := new(big.Int).Rand(r, limit)
		values = append(values, x.Sub(x, offset))
	}
	return values, mask
}

func checkBits(t *testing.T, r *rand.Rand, width int, signed bool) {
	t.Helper()
	values, mask := bitOperands(r, width, signed)
	for i, x := range values {
		y := values[(i+1)%len(values)]
		a, _ := FromBig(x)
		b, _ := FromBig(y)
		check := func(op string, got Value, want *big.Int) {
			t.Helper()
			if got.Big().Cmp(want) != 0 {
				t.Fatalf("width=%d signed=%t x=%s y=%s op=%s got=%s want=%s", width, signed, x, y, op, got, want)
			}
		}
		check("&", a.And(b, signed), new(big.Int).And(x, y))
		check("|", a.Or(b, signed), new(big.Int).Or(x, y))
		check("^", a.Xor(b, signed), new(big.Int).Xor(x, y))
		inv := new(big.Int).Not(x)
		if !signed {
			inv.And(inv, mask)
		}
		check("~", a.Not(width, signed), inv)
		for _, n := range []uint{0, uint(width - 1), uint(i % width)} {
			check(">>", a.Rsh(n), new(big.Int).Rsh(x, n))
			want := new(big.Int).Lsh(x, n)
			got, ok := a.Lsh(n)
			if ok != (want.BitLen() <= 128) {
				t.Fatalf("wrong overflow: %s << %d", x, n)
			}
			if ok {
				check("<<", got, want)
			}
		}
	}
}
