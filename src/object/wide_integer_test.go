package object

import (
	"math/big"
	"monkey-go/src/types"
	"testing"
)

func TestWideIntegerBackingStorageAndHashIdentity(t *testing.T) {
	input, _ := new(big.Int).SetString("18446744073709551615", 10)
	a, ok := NewFixedIntegerBig(types.U64, input)
	if !ok {
		t.Fatal("u64 rejected")
	}
	b, ok := NewFixedIntegerBig(types.U128, input)
	if !ok {
		t.Fatal("u128 rejected")
	}
	if a.HashKey() != b.HashKey() || CompareNumbers(a, b) != 0 {
		t.Fatal("equal widths have different keys")
	}
	input.SetInt64(0)
	a.BigValue().SetInt64(1)
	if a.Inspect() != "18446744073709551615" {
		t.Fatal("mutable big.Int alias leaked")
	}
	high := new(big.Int).Lsh(big.NewInt(1), 64)
	high.Add(high, big.NewInt(1))
	c, _ := NewFixedIntegerBig(types.U128, high)
	negative, _ := NewFixedIntegerBig(types.I128, new(big.Int).Neg(high))
	if c.HashKey() == (&Integer{Value: 1}).HashKey() || c.HashKey() == negative.HashKey() {
		t.Fatal("wide integer hash truncated")
	}
	if CompareNumbers(c, &Float{Value: 0x1p64}) <= 0 || CompareNumbers(negative, &Float{Value: -0x1p64}) >= 0 {
		t.Fatal("wide integer comparison rounded")
	}
	if _, ok := NewFixedIntegerBig(types.U128, new(big.Int).Lsh(big.NewInt(1), 128)); ok {
		t.Fatal("overflow accepted")
	}
}
