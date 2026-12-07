package object

import (
	"math"
	"math/big"
	"monkey-go/src/types"
	"strconv"
	"strings"
)

// FixedInteger is immutable, including its big.Int backing storage.
// Every supported non-default integer width uses the same representation.
// The constructor and accessor copy their input/output to prevent aliasing.
type FixedInteger struct {
	value big.Int
	descriptor *types.Type
}

func NewFixedInteger(typ *types.Type,value int64) (*FixedInteger,bool) {
	return NewFixedIntegerBig(typ,big.NewInt(value))
}

func NewFixedIntegerBig(typ *types.Type,value *big.Int) (*FixedInteger,bool) {
	if !types.FixedNumeric(typ) || !types.IntegerFitsBig(typ,value) {
		return nil,false
	}
	out:=&FixedInteger{descriptor:typ}
	out.value.Set(value)
	return out,true
}

func (v *FixedInteger) Type() ObjectType { return ObjectType(strings.ToUpper(v.descriptor.String())) }
func (v *FixedInteger) Inspect() string { return v.value.String() }
func (v *FixedInteger) BigValue() *big.Int { return new(big.Int).Set(&v.value) }
func (v *FixedInteger) Descriptor() *types.Type { return v.descriptor }

// Integer equality is numeric across widths. Large values require the
// complete canonical magnitude, not a truncated low 64-bit hash.
func (v *FixedInteger) HashKey() HashKey {
	if v.value.IsInt64() {
		return HashKey{Type:INTEGER_OBJ,Value:uint64(v.value.Int64())}
	}
	return HashKey{Type:INTEGER_OBJ,WideInteger:v.value.String()}
}

// Float32 holds an actual binary32 value, not an unrounded binary64.
type Float32 struct { Value float32 }

func (v *Float32) Type() ObjectType { return "F32" }
func (v *Float32) Inspect() string {
	text := strconv.FormatFloat(float64(v.Value),'g',-1,32)
	if !strings.ContainsAny(text,".eE") && !math.IsNaN(float64(v.Value)) && !math.IsInf(float64(v.Value),0) {
		text += ".0"
	}
	return text
}

// NumberDescriptor does not change legacy object tags or public APIs.
func NumberDescriptor(value Object) *types.Type {
	switch v:=value.(type) {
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

func IntegerNumber(value Object) (int64,bool) {
	switch v:=value.(type) {
	case *Integer:
		return v.Value,true
	case *FixedInteger:
		if v.value.IsInt64() {
			return v.value.Int64(),true
		}
		return 0,false
	default:
		return 0,false
	}
}

func BigIntegerNumber(value Object) (*big.Int,bool) {
	switch v:=value.(type) {
	case *Integer:
		return big.NewInt(v.Value),true
	case *FixedInteger:
		return v.BigValue(),true
	default:
		return nil,false
	}
}

func FloatingNumber(value Object) (float64,bool) {
	switch v:=value.(type) {
	case *Float:
		return v.Value,true
	case *Float32:
		return float64(v.Value),true
	default:
		return 0,false
	}
}

func FiniteNumber(value Object) bool {
	if f,ok:=FloatingNumber(value);ok {
		return !math.IsNaN(f) && !math.IsInf(f,0)
	}
	return true
}
