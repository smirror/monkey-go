package types

import (
	"math"
	"testing"
)

func TestIntegerWidthBoundaries(t *testing.T) {
	for _, tc := range []struct {
		typ      *Type
		min, max int64
	}{
		{I32, math.MinInt32, math.MaxInt32}, {U8, 0, math.MaxUint8}, {U32, 0, math.MaxUint32},
	} {
		for _, v := range []int64{tc.min, tc.max} {
			if !IntegerFits(tc.typ, v) {
				t.Fatal(tc.typ, v)
			}
		}
		for _, v := range []int64{tc.min - 1, tc.max + 1} {
			if IntegerFits(tc.typ, v) {
				t.Fatal("out-of-range integer accepted", tc.typ, v)
			}
		}
		if Assignable(tc.typ, I64) || Assignable(I64, tc.typ) {
			t.Fatal("implicit width conversion")
		}
	}
	if !IntegerFits(I64, math.MinInt64) || !IntegerFits(I64, math.MaxInt64) || IntegerFits(F32, 0) {
		t.Fatal("incorrect default/float range")
	}
	for _, typ := range []*Type{U8, U32} {
		if _, err := Unary("-", typ); err == nil {
			t.Fatal("unsigned negation accepted")
		}
	}
}
