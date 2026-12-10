package types

import (
	"fmt"
	"sync/atomic"
)

var nextDefined atomic.Uint64

// NewDefined creates a closed nominal descriptor independent of its base.
// This first implementation supports primitive numeric bases only. The base
// is metadata, not a structural type argument that a solver may substitute.
func NewDefined(name string, base *Type) (*Type,error) {
	if name=="" || !RuntimeNumeric(base) {
		return nil,fmt.Errorf("defined types currently require a primitive numeric base")
	}
	order:=nextDefined.Add(1)
	return &Type{kind:Defined,id:ID(fmt.Sprintf("defined#%020d:%s",order,name)),structName:name,definedBase:base,definedOrder:order},nil
}

func (t *Type) DefinedName() string {
	if t.Kind()!=Defined{return ""}
	return t.structName
}
func (t *Type) DefinedBase() *Type {
	if t.Kind()!=Defined{return nil}
	return t.definedBase
}
func (t *Type) DefinedOrder() uint64 {
	if t.Kind()!=Defined{return 0}
	return t.definedOrder
}

// Defined types inherit numeric operations, not implicit conversions.
// The same nominal type is required for both operands. Predicates have
// Bool results; value-producing arithmetic preserves the nominal identity.
func definedBinary(operator string,left,right *Type)(Operation,error){
	if !Equal(left,right) || left.Kind()!=Defined{
		return unsupportedOperator(operator,left,right)
	}
	switch operator{
	case "+","-","*","/","%","==","!=","<","<=",">",">=":
		op,err:=Binary(operator,left.definedBase,right.definedBase)
		if err!=nil{return Operation{},err}
		if !Equal(op.Result,Bool){op.Result=left}
		return op,nil
	default:
		return unsupportedOperator(operator,left,right)
	}
}
