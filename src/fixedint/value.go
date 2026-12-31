// Package fixedint implements bounded signed-magnitude integer arithmetic.
package fixedint

import (
	"encoding/binary"
	"math"
	"math/big"
	"math/bits"
)

// Value is immutable and comparable; zero is always nonnegative.
// A magnitude occupies exactly two machine-independent uint64 limbs.
type Value struct {
	hi, lo   uint64
	negative bool
}

func FromInt64(n int64) Value {
	if n < 0 {
		return Value{lo: -uint64(n), negative: true}
	}
	return Value{lo: uint64(n)}
}

func FromBig(n *big.Int) (Value, bool) {
	if n == nil || n.BitLen() > 128 {
		return Value{}, false
	}
	var b [16]byte
	n.FillBytes(b[:])
	return Value{hi: binary.BigEndian.Uint64(b[:8]), lo: binary.BigEndian.Uint64(b[8:]), negative: n.Sign() < 0}, true
}

func (v Value) Big() *big.Int {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], v.hi)
	binary.BigEndian.PutUint64(b[8:], v.lo)
	n := new(big.Int).SetBytes(b[:])
	if v.negative {
		n.Neg(n)
	}
	return n
}

func (v Value) Words() (uint64, uint64, bool) { return v.hi, v.lo, v.negative }
func (v Value) String() string                { return v.Big().String() }
func (v Value) IsZero() bool                  { return v.hi|v.lo == 0 }

func (v Value) Neg() Value {
	if !v.IsZero() {
		v.negative = !v.negative
	}
	return v
}

func (v Value) BitLen() int {
	if v.hi != 0 {
		return 64 + bits.Len64(v.hi)
	}
	return bits.Len64(v.lo)
}

func (v Value) Fits(width int, signed bool) bool {
	if !signed {
		return !v.negative && v.BitLen() <= width
	}
	n := v.BitLen()
	return n < width || n == width && v.negative && bits.OnesCount64(v.hi)+bits.OnesCount64(v.lo) == 1
}

func (v Value) Int64() (int64, bool) {
	if !v.Fits(64, true) {
		return 0, false
	}
	if v.negative {
		return int64(-v.lo), true
	}
	return int64(v.lo), true
}

func cmpMag(a, b Value) int {
	if a.hi < b.hi || a.hi == b.hi && a.lo < b.lo {
		return -1
	}
	if a.hi > b.hi || a.lo > b.lo {
		return 1
	}
	return 0
}

func (v Value) Cmp(b Value) int {
	if v.negative != b.negative {
		if v.negative {
			return -1
		}
		return 1
	}
	order := cmpMag(v, b)
	if v.negative {
		return -order
	}
	return order
}

// CmpFloat64 compares with a finite binary64 without rounding the integer.
// Above 2^64 all binary64 values are integral. Splitting at that power of
// two is exact, and the high/low conversions are within uint64 range.
func (v Value) CmpFloat64(f float64) int {
	negative := f < 0
	if v.negative != negative {
		if v.negative {
			return -1
		}
		return 1
	}
	order := v.cmpAbsFloat64(math.Abs(f))
	if negative {
		return -order
	}
	return order
}

func (v Value) cmpAbsFloat64(f float64) int {
	if f >= 0x1p128 {
		return -1
	}
	if f < 0x1p64 {
		order := cmpMag(v, Value{lo: uint64(f)})
		if order == 0 && f != math.Trunc(f) {
			return -1
		}
		return order
	}
	hi := uint64(math.Ldexp(f, -64))
	lo := uint64(f - math.Ldexp(float64(hi), 64))
	return cmpMag(v, Value{hi: hi, lo: lo})
}

func canonical(v Value) Value {
	if v.IsZero() {
		v.negative = false
	}
	return v
}

func subMag(a, b Value) Value {
	lo, borrow := bits.Sub64(a.lo, b.lo, 0)
	hi, _ := bits.Sub64(a.hi, b.hi, borrow)
	return canonical(Value{hi: hi, lo: lo, negative: a.negative})
}
