package fixedint

import "math/bits"

// Use 128-bit sign extension internally. Equal-width inputs preserve all
// higher sign bits under &, | and ^, so only unsigned ~ needs a mask.
func (v Value) twos() Value {
	if v.negative {
		lo, carry := bits.Add64(^v.lo, 1, 0)
		return Value{hi: ^v.hi + carry, lo: lo}
	}
	return v
}

func (v Value) fromTwos(signed bool) Value {
	if !signed || v.hi>>63 == 0 {
		return v
	}
	v.negative = true
	return v.twos().Neg()
}

func (v Value) And(w Value, signed bool) Value {
	a, b := v.twos(), w.twos()
	return Value{hi: a.hi & b.hi, lo: a.lo & b.lo}.fromTwos(signed)
}

func (v Value) Or(w Value, signed bool) Value {
	a, b := v.twos(), w.twos()
	return Value{hi: a.hi | b.hi, lo: a.lo | b.lo}.fromTwos(signed)
}

func (v Value) Xor(w Value, signed bool) Value {
	a, b := v.twos(), w.twos()
	return Value{hi: a.hi ^ b.hi, lo: a.lo ^ b.lo}.fromTwos(signed)
}

func (v Value) Not(width int, signed bool) Value {
	if signed {
		return v.Xor(FromInt64(-1), true)
	}
	mask := Value{lo: 1<<min(width, 64) - 1, hi: 1<<max(width-64, 0) - 1}
	return v.Xor(mask, false)
}

func (v Value) Lsh(n uint) (Value, bool) {
	if n >= 128 || v.BitLen() > 128-int(n) {
		return Value{}, false
	}
	if n >= 64 {
		return Value{hi: v.lo << (n - 64), negative: v.negative}, true
	}
	return Value{hi: v.hi<<n | v.lo>>(64-n), lo: v.lo << n, negative: v.negative}, true
}

// For negative values floor(-a / 2^n) = -(((a - 1) >> n) + 1).
func (v Value) Rsh(n uint) Value {
	if v.negative {
		magnitude := subMag(v.Neg(), FromInt64(1))
		result, _ := magnitude.Rsh(n).Add(FromInt64(1))
		return result.Neg()
	}
	if n >= 64 {
		return Value{lo: v.hi >> (n - 64)}
	}
	return Value{hi: v.hi >> n, lo: v.lo>>n | v.hi<<(64-n)}
}
