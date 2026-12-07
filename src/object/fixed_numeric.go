package object

import (
	"math"
	"monkey-go/src/types"
	"strconv"
	"strings"
)

// FixedInteger covers the supported <=32-bit integer widths. Keeping the
// value and descriptor private prevents accidental creation of invalid
// narrow integers through the normal construction API.
type FixedInteger struct {
	value int64
	descriptor *types.Type
}

func NewFixedInteger(typ *types.Type, value int64) (*FixedInteger,bool) {
	if !types.FixedNumeric(typ) || !types.IntegerFits(typ,value) {
		return nil,false
	}
	return &FixedInteger{value:value,descriptor:typ},true
}

func (v *FixedInteger) Type() ObjectType { return ObjectType(strings.ToUpper(v.descriptor.String())) }
func (v *FixedInteger) Inspect() string { return strconv.FormatInt(v.value,10) }
func (v *FixedInteger) Value() int64 { return v.value }
func (v *FixedInteger) Descriptor() *types.Type { return v.descriptor }

// Integer equality is numeric across widths; normalize the hash identity
// as well, so equal integer keys remain equal in union-key maps.
func (v *FixedInteger) HashKey() HashKey {
	return HashKey{Type:INTEGER_OBJ,Value:uint64(v.value)}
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
		return v.value,true
	default:
		return 0,false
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
