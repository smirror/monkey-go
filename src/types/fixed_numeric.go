package types

import "math/big"

// FixedNumeric denotes implemented non-default numeric widths. i64/f64
// retain the existing native execution path.
func FixedNumeric(t *Type) bool {
	return supportedInteger(t) && !Equal(t,I64) || Equal(t,F32)
}

func supportedInteger(t *Type) bool {
	if t.Kind()!=Integer { return false }
	switch t.NumericWidth() {
	case 8,16,32,64,128:
		return true
	default:
		return false
	}
}

// IntegerFitsBig is the single range rule for literals, conversions, and
// arithmetic. No narrowing or two's-complement wrapping occurs.
func IntegerFitsBig(t *Type,value *big.Int) bool {
	if !supportedInteger(t) || value==nil {
		return false
	}
	width:=t.NumericWidth()
	if !t.Signed() {
		return value.Sign()>=0 && value.BitLen()<=width
	}
	if value.BitLen()<width {
		return true
	}
	if value.Sign()>=0 || value.BitLen()>width {
		return false
	}
	// The signed minimum is the one negative value with bit length width.
	min:=new(big.Int).Lsh(big.NewInt(1),uint(width-1))
	min.Neg(min)
	return value.Cmp(min)==0
}

func IntegerFits(t *Type,value int64) bool {
	return IntegerFitsBig(t,big.NewInt(value))
}
