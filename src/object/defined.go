package object

import "monkey-go/src/types"

// DefinedValue retains nominal identity across storage, aliasing and calls.
// Its immutable primitive payload uses existing checked numeric operations.
// Defined numbers must not masquerade as primitive NumberDescriptor values.
type DefinedValue interface{
	Object
	DefinedType() *types.Type
	BaseValue() Object
}

type definedNumber struct{
	layout *types.Type
	base Object
}

func(v *definedNumber)Type()ObjectType{return DEFINED_OBJ}
func(v *definedNumber)Inspect()string{return v.layout.DefinedName()+"("+v.base.Inspect()+")"}
func(v *definedNumber)DefinedType()*types.Type{return v.layout}
func(v *definedNumber)BaseValue()Object{return v.base}

// Only integer-based defined types implement Hashable. Floating-point
// defined types retain the primitive restriction against float keys.
type definedInteger struct{*definedNumber}

func(v *definedInteger)HashKey()HashKey{
	key:=v.base.(Hashable).HashKey()
	key.Nominal=string(v.layout.ID())
	return key
}

func NewDefinedValue(layout *types.Type,base Object)(DefinedValue,bool){
	if layout.Kind()!=types.Defined || !types.Equal(layout.DefinedBase(),NumberDescriptor(base)) || !FiniteNumber(base){
		return nil,false
	}
	v:=&definedNumber{layout:layout,base:base}
	if layout.DefinedBase().Kind()==types.Integer{return &definedInteger{v},true}
	return v,true
}
