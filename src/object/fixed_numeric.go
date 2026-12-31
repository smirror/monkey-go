package object

import (
	"math"
	"math/big"
	"monkey-go/src/fixedint"
	"monkey-go/src/types"
	"strconv"
	"strings"
)

// FixedInteger uses an immutable two-word value. No big.Int allocation is
// required for arithmetic or comparison. BigValue is a boundary copy.
type FixedInteger struct {
	value      fixedint.Value
	descriptor *types.Type
}

func NewFixedInteger(typ *types.Type, value int64) (*FixedInteger, bool) {
	return NewFixedIntegerValue(typ, fixedint.FromInt64(value))
}

func NewFixedIntegerBig(typ *types.Type, value *big.Int) (*FixedInteger, bool) {
	n, ok := fixedint.FromBig(value)
	if !ok {
		return nil, false
	}
	return NewFixedIntegerValue(typ, n)
}

func NewFixedIntegerValue(typ *types.Type, value fixedint.Value) (*FixedInteger, bool) {
	if !types.FixedNumeric(typ) || !types.IntegerFitsValue(typ, value) {
		return nil, false
	}
	return &FixedInteger{value: value, descriptor: typ}, true
}

func (v *FixedInteger) Type() ObjectType {
	switch v.descriptor.ID() {
	case "i8":
		return "I8"
	case "i16":
		return "I16"
	case "i32":
		return "I32"
	case "i128":
		return "I128"
	case "u8":
		return "U8"
	case "u16":
		return "U16"
	case "u32":
		return "U32"
	case "u64":
		return "U64"
	case "u128":
		return "U128"
	}
	return ObjectType(strings.ToUpper(v.descriptor.String()))
}
func (v *FixedInteger) Inspect() string         { return v.value.String() }
func (v *FixedInteger) BigValue() *big.Int      { return v.value.Big() }
func (v *FixedInteger) Descriptor() *types.Type { return v.descriptor }

// Normalize integer key identity across widths without decimal formatting.
func (v *FixedInteger) HashKey() HashKey {
	if n, ok := v.value.Int64(); ok {
		return HashKey{Type: INTEGER_OBJ, Value: uint64(n)}
	}
	hi, lo, negative := v.value.Words()
	tag := uint8(1)
	if negative {
		tag = 2
	}
	return HashKey{Type: INTEGER_OBJ, Value: lo, WideHigh: hi, WideTag: tag}
}

// Float32 holds an actual binary32 value, not an unrounded binary64.
type Float32 struct{ Value float32 }

func (v *Float32) Type() ObjectType { return "F32" }
func (v *Float32) Inspect() string {
	text := strconv.FormatFloat(float64(v.Value), 'g', -1, 32)
	if !strings.ContainsAny(text, ".eE") && !math.IsNaN(float64(v.Value)) && !math.IsInf(float64(v.Value), 0) {
		text += ".0"
	}
	return text
}

// NumberDescriptor does not change legacy object tags or public APIs.
func NumberDescriptor(value Object) *types.Type {
	switch v := value.(type) {
	case *Integer:
		return types.I64
	case *Float:
		return types.F64
	case *FixedInteger:
		return v.descriptor
	case *Float32:
		return types.F32
	default:
		return nil
	}
}

func IntegerNumber(value Object) (int64, bool) {
	switch v := value.(type) {
	case *Integer:
		return v.Value, true
	case *FixedInteger:
		return v.value.Int64()
	default:
		return 0, false
	}
}

func BigIntegerNumber(value Object) (*big.Int, bool) {
	switch v := value.(type) {
	case *Integer:
		return big.NewInt(v.Value), true
	case *FixedInteger:
		return v.BigValue(), true
	default:
		return nil, false
	}
}

func FloatingNumber(value Object) (float64, bool) {
	switch v := value.(type) {
	case *Float:
		return v.Value, true
	case *Float32:
		return float64(v.Value), true
	default:
		return 0, false
	}
}

func FiniteNumber(value Object) bool {
	if f, ok := FloatingNumber(value); ok {
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	}
	return true
}

func FixedIntegerNumber(value Object) (fixedint.Value, bool) {
	switch v := value.(type) {
	case *Integer:
		return fixedint.FromInt64(v.Value), true
	case *FixedInteger:
		return v.value, true
	default:
		return fixedint.Value{}, false
	}
}
