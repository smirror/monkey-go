package object

import (
	"math"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func TestFixedNumericIdentityAndExactOrder(t *testing.T) {
	u, ok := NewFixedInteger(types.U32, math.MaxUint32)
	if !ok || u.Type() != "U32" || u.Inspect() != "4294967295" {
		t.Fatal("invalid u32")
	}
	if u.HashKey() != (&Integer{Value: math.MaxUint32}).HashKey() {
		t.Fatal("equal integer keys have different hashes")
	}
	for _, v := range []Object{&Integer{Value: math.MaxUint32}, &Float{Value: math.MaxUint32}} {
		eq, err := EqualValues(u, v)
		if err != nil || !eq || CompareNumbers(u, v) != 0 || CompareNumbers(v, u) != 0 {
			t.Fatal("numeric identity mismatch")
		}
	}
	f := &Float32{Value: float32(0.1)}
	d := &Float{Value: 0.1}
	if CompareNumbers(f, d) <= 0 || CompareNumbers(d, f) >= 0 {
		t.Fatal("comparison rounded away difference")
	}
	if eq, err := EqualValues(f, d); err != nil || eq {
		t.Fatal("binary32/f64 equality")
	}
	if _, err := EqualValues(&Float32{Value: float32(math.Inf(1))}, f); err == nil {
		t.Fatal("nonfinite equality accepted")
	}
	if _, ok := NewFixedInteger(types.I32, math.MaxInt32+1); ok {
		t.Fatal("invalid integer accepted")
	}
	if _, ok := NewFixedInteger(types.F32, 0); ok {
		t.Fatal("float descriptor accepted as integer")
	}
}

func TestFixedIntegerTags(t *testing.T) {
	for _, typ := range []*types.Type{types.I8, types.I16, types.I32, types.I128, types.U8, types.U16, types.U32, types.U64, types.U128} {
		n, ok := NewFixedInteger(typ, 1)
		if !ok || string(n.Type()) != strings.ToUpper(typ.String()) {
			t.Errorf("unexpected tag for %s", typ)
		}
	}
}
