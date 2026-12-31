package fixedint

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func TestDifferentialArithmetic(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 200000; i++ {
		a, b := randomOperands(r, i)
		x, y := a.Big(), b.Big()
		assertBinary(t, a, b, x, y, Value.Add, new(big.Int).Add)
		assertBinary(t, a, b, x, y, Value.Sub, new(big.Int).Sub)
		assertBinary(t, a, b, x, y, Value.Mul, new(big.Int).Mul)
		assertDivision(t, a, b, x, y)
		if a.Cmp(b) != x.Cmp(y) {
			t.Fatal("integer comparison", a, b)
		}
	}
}

func randomOperands(r *rand.Rand, i int) (Value, Value) {
	a := Value{hi: r.Uint64(), lo: r.Uint64(), negative: r.Intn(2) == 0}
	b := Value{hi: r.Uint64(), lo: r.Uint64(), negative: r.Intn(2) == 0}
	switch i % 5 {
	case 0:
		b.hi = 0
	case 1:
		a.hi, b.hi = 0, 0
	case 2:
		b.hi >>= uint(i % 64)
	case 3:
		b.hi = 1
	}
	return canonical(a), canonical(b)
}

func assertBinary(t *testing.T, a, b Value, x, y *big.Int, operation func(Value, Value) (Value, bool), reference func(*big.Int, *big.Int) *big.Int) {
	t.Helper()
	got, ok := operation(a, b)
	want := reference(x, y)
	if ok != (want.BitLen() <= 128) || ok && got.Big().Cmp(want) != 0 {
		t.Fatalf("arithmetic: %s %s got %s want %s", x, y, got, want)
	}
}

func assertDivision(t *testing.T, a, b Value, x, y *big.Int) {
	t.Helper()
	q, m, ok := a.QuoRem(b)
	if b.IsZero() {
		if ok {
			t.Fatal("division by zero accepted")
		}
		return
	}
	wq, wm := new(big.Int), new(big.Int)
	wq.QuoRem(x, y, wm)
	if !ok || q.Big().Cmp(wq) != 0 || m.Big().Cmp(wm) != 0 {
		t.Fatalf("division: %s / %s got %s remainder %s want %s remainder %s", x, y, q, m, wq, wm)
	}
}

func TestLimbAndSignBoundaries(t *testing.T) {
	max := Value{hi: math.MaxUint64, lo: math.MaxUint64}
	one := FromInt64(1)
	zero := Value{}
	for _, a := range []Value{zero, one, one.Neg(), {lo: math.MaxUint64}, {hi: 1}, {hi: 1, lo: 1}, {hi: 1 << 63, negative: true}, max, max.Neg()} {
		for _, b := range []Value{zero, one, one.Neg(), {lo: math.MaxUint64}, {hi: 1}, {hi: 1, lo: 1}, max, max.Neg()} {
			x, y := a.Big(), b.Big()
			assertBinary(t, a, b, x, y, Value.Add, new(big.Int).Add)
			assertBinary(t, a, b, x, y, Value.Sub, new(big.Int).Sub)
			assertBinary(t, a, b, x, y, Value.Mul, new(big.Int).Mul)
			assertDivision(t, a, b, x, y)
		}
		n, ok := FromBig(a.Big())
		if !ok || n != a {
			t.Fatal("round trip", a, n)
		}
		if out, _ := a.Sub(a); out != zero {
			t.Fatal("negative zero")
		}
	}
	if _, ok := FromBig(new(big.Int).Lsh(big.NewInt(1), 128)); ok {
		t.Fatal("oversized magnitude")
	}
	if _, ok := FromBig(nil); ok {
		t.Fatal("nil magnitude")
	}
	for _, n := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		if got, ok := FromInt64(n).Int64(); !ok || got != n {
			t.Fatal("int64 round trip", n)
		}
	}
	if _, ok := max.Int64(); ok {
		t.Fatal("wide int64 conversion")
	}
}

func TestExactFloatComparison(t *testing.T) {
	r := rand.New(rand.NewSource(99))
	for i := 0; i < 100000; i++ {
		v, _ := randomOperands(r, i)
		f := math.Float64frombits(r.Uint64())
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		want := new(big.Float).SetInt(v.Big()).Cmp(new(big.Float).SetFloat64(f))
		if got := v.CmpFloat64(f); got != want {
			t.Fatalf("%s vs %g: got %d want %d", v, f, got, want)
		}
	}
	values := []Value{{}, {lo: 1}, {lo: math.MaxUint64}, {hi: 1}, {hi: 1, lo: 1}, {hi: math.MaxUint64, lo: math.MaxUint64}}
	floats := []float64{0.0, math.Copysign(0, -1), 0.5, math.SmallestNonzeroFloat64, 0x1p63, 0x1p64, math.Nextafter(0x1p64, 0), math.Nextafter(0x1p128, 0), 0x1p128, math.MaxFloat64}
	for _, v := range values {
		for _, f := range floats {
			for _, integer := range []Value{v, v.Neg()} {
				for _, number := range []float64{f, -f} {
					want := new(big.Float).SetInt(integer.Big()).Cmp(new(big.Float).SetFloat64(number))
					if got := integer.CmpFloat64(number); got != want {
						t.Fatal("float boundary", integer, number, got, want)
					}
				}
			}
		}
	}
}
