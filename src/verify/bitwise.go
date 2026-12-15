package verify

import (
	"fmt"
	"math/big"
	"monkey-go/src/types"
	"strconv"
)

// Only bit operations use bit vectors. Restore the signed mathematical
// value before returning to the checked integer encoding.
func (e *encoder) bitwise(op string, typ *types.Type, a, b term) term {
	e.usesBits = true
	width := typ.NumericWidth()
	cast := fmt.Sprintf("(_ int2bv %d)", width)
	x := app(cast, a.value)
	safe := all(a.safe, b.safe)
	var bits string
	switch op {
	case "~":
		bits = app("bvnot", x)
	case "&", "|", "^":
		name := map[string]string{"&": "bvand", "|": "bvor", "^": "bvxor"}[op]
		bits = app(name, x, app(cast, b.value))
	case "<<", ">>":
		right := "bvlshr"
		if typ.Signed() {
			right = "bvashr"
		}
		safe = all(safe, app("<=", "0", b.value), app("<", b.value, strconv.Itoa(width)))
		count := app(cast, b.value)
		bits = app(right, x, count)
		if op == "<<" {
			bits = app("bvshl", x, count)
			// Undoing the shift must recover every bit, including the sign.
			safe = all(safe, app("=", app(right, bits, count), x))
		}
	}
	v := e.define("Int", app("bv2int", bits))
	if typ.Signed() {
		modulus := new(big.Int).Lsh(big.NewInt(1), uint(width))
		sign := new(big.Int).Rsh(modulus, 1)
		v = app("ite", app("<", v, sign.String()), v, app("-", v, modulus.String()))
	}
	return e.result(typ, v, safe)
}
