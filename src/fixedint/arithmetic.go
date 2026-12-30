package fixedint

import "math/bits"

// Add, Sub and Mul report magnitude overflow above 128 bits. The caller
// separately checks the declared signed/unsigned width.
func (a Value) Add(b Value) (Value, bool) {
	if a.negative != b.negative {
		if cmpMag(a, b) < 0 {
			return subMag(b, a), true
		}
		return subMag(a, b), true
	}
	lo, carry := bits.Add64(a.lo, b.lo, 0)
	hi, carry := bits.Add64(a.hi, b.hi, carry)
	return Value{hi: hi, lo: lo, negative: a.negative}, carry == 0
}

func (a Value) Sub(b Value) (Value, bool) {
	return a.Add(b.Neg())
}

func (a Value) Mul(b Value) (Value, bool) {
	if a.hi != 0 && b.hi != 0 {
		return Value{}, false
	}
	hi, lo := bits.Mul64(a.lo, b.lo)
	h1, l1 := bits.Mul64(a.hi, b.lo)
	h2, l2 := bits.Mul64(a.lo, b.hi)
	hi, c1 := bits.Add64(hi, l1, 0)
	hi, c2 := bits.Add64(hi, l2, 0)
	return canonical(Value{hi: hi, lo: lo, negative: a.negative != b.negative}), h1|h2|c1|c2 == 0
}

// QuoRem truncates toward zero; the remainder has the dividend's sign.
// A false result denotes division by zero.
func (a Value) QuoRem(b Value) (Value, Value, bool) {
	if b.IsZero() {
		return Value{}, Value{}, false
	}
	negative := a.negative != b.negative
	remNegative := a.negative
	a.negative = false
	b.negative = false
	q, r := divMag(a, b)
	q.negative = negative
	r.negative = remNegative
	return canonical(q), canonical(r), true
}

func divMag(a, b Value) (Value, Value) {
	if cmpMag(a, b) < 0 {
		return Value{}, a
	}
	if b.hi == 0 {
		if a.hi == 0 {
			return Value{lo: a.lo / b.lo}, Value{lo: a.lo % b.lo}
		}
		qhi, rem := bits.Div64(0, a.hi, b.lo)
		qlo, rem := bits.Div64(rem, a.lo, b.lo)
		return Value{hi: qhi, lo: qlo}, Value{lo: rem}
	}
	return divTwoWords(a, b)
}

// Normalize a two-word divisor. Its quotient is at most one word.
// Estimate from the leading words, then correct the low-word product
// (Knuth's two-limb quotient-digit algorithm, at most two corrections).
func divTwoWords(a, b Value) (Value, Value) {
	s := uint(bits.LeadingZeros64(b.hi))
	v1 := b.hi<<s | b.lo>>(64-s)
	v0 := b.lo << s
	u2 := a.hi >> (64 - s)
	u1 := a.hi<<s | a.lo>>(64-s)
	u0 := a.lo << s
	q, r := bits.Div64(u2, u1, v1)
	q = correctQuotient(q, r, v1, v0, u0)
	quotient := Value{lo: q}
	product, _ := b.Mul(quotient) // corrected quotient guarantees <= dividend
	return quotient, subMag(a, product)
}

func correctQuotient(q, r, v1, v0, u0 uint64) uint64 {
	for {
		hi, lo := bits.Mul64(q, v0)
		if hi < r || hi == r && lo <= u0 {
			return q
		}
		q--
		var carry uint64
		r, carry = bits.Add64(r, v1, 0)
		if carry != 0 {
			return q
		}
	}
}
