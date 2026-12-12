package object

import "monkey-go/src/types"

// DefinedValue retains the immediate base and nominal identity. A chained
// scalar is not implicitly converted to its final primitive.
type DefinedValue interface{
	Object
	DefinedType() *types.Type
	BaseValue() Object
}

type definedScalar struct{
	layout *types.Type
	base Object
}

func(v *definedScalar)Type()ObjectType{return DEFINED_OBJ}
func(v *definedScalar)Inspect()string{return v.layout.DefinedName()+"("+v.base.Inspect()+")"}
func(v *definedScalar)DefinedType()*types.Type{return v.layout}
func(v *definedScalar)BaseValue()Object{return v.base}

type definedHashable struct{*definedScalar}

func(v *definedHashable)HashKey()HashKey{
	key:=v.base.(Hashable).HashKey()
	key.Nominal=string(v.layout.ID())
	return key
}

// ScalarDescriptor describes only supported scalar runtime values. Keep
// NumberDescriptor primitive-only so arithmetic never silently treats
// a nominal numeric value as its base.
func ScalarDescriptor(value Object)*types.Type{
	switch v:=value.(type){
	case *Boolean:return types.Bool
	case *String:return types.Text
	case DefinedValue:return v.DefinedType()
	default:return NumberDescriptor(value)
	}
}

// PrimitiveScalarValue is used only at representation boundaries such
// as key ordering. It is not an implicit source-language conversion.
func PrimitiveScalarValue(value Object)Object{
	for{
		v,ok:=value.(DefinedValue)
		if !ok{return value}
		value=v.BaseValue()
	}
}

func NewDefinedValue(layout *types.Type,base Object)(DefinedValue,bool){
	if layout.Kind()!=types.Defined{return nil,false}
	if !types.Equal(layout.DefinedBase(),ScalarDescriptor(base)){return nil,false}
	if !FiniteNumber(PrimitiveScalarValue(base)){return nil,false}
	v:=&definedScalar{layout:layout,base:base}
	if _,ok:=base.(Hashable);ok{return &definedHashable{v},true}
	return v,true
}
