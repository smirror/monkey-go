package types

import (
	"math/big"
	"testing"
)

func TestAllIntegerWidthsShareBounds(t *testing.T) {
	for _, typ := range []*Type{I8, I16, I32, I64, I128, U8, U16, U32, U64, U128} {
		bits := typ.NumericWidth()
		min := new(big.Int)
		max := new(big.Int).Lsh(big.NewInt(1), uint(bits))
		if typ.Signed() {
			max.Rsh(max, 1)
			min.Neg(max)
		}
		max.Sub(max, big.NewInt(1))
		if !RuntimeNumeric(typ) || !IntegerFitsBig(typ, min) || !IntegerFitsBig(typ, max) {
			t.Fatal("valid bounds rejected", typ)
		}
		if IntegerFitsBig(typ, new(big.Int).Sub(min, big.NewInt(1))) || IntegerFitsBig(typ, new(big.Int).Add(max, big.NewInt(1))) {
			t.Fatal("invalid bounds accepted", typ)
		}
		if typ != I64 && (Assignable(typ, I64) || Assignable(I64, typ)) {
			t.Fatal("implicit conversion", typ)
		}
		if op, err := Binary("+", typ, typ); err != nil || !Equal(op.Result, typ) {
			t.Fatal("width not retained", typ, err)
		}
	}
}
