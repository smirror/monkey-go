package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

type sequenceMetadata struct{
	rank,shape,data string
	dataType *types.Type
}

// Matrix data is already in logical row-major order in the SMT layout.
// Array flatten is identity, even when its elements are themselves arrays.
func(e *encoder) sequenceLayout(receiver term)sequenceMetadata{
	if receiver.typ.Kind()==types.Array{
		return sequenceMetadata{"1",app("seq.unit",app("seq.len",receiver.value)),receiver.value,receiver.typ}
	}
	l:=e.layouts[receiver.typ.ID()]
	rows,cols:=l.field(0,0,receiver.value),l.field(0,1,receiver.value)
	return sequenceMetadata{"2",app("seq.++",app("seq.unit",rows),app("seq.unit",cols)),l.field(0,2,receiver.value),l.variants[0][2]}
}

func(e *encoder)sequenceMetadata(n *ast.CallExpression,name string,receiver term,t *types.Type)(term,error){
	if len(n.Arguments)!=0{return term{},unsupported(n,"unsupported sequence method arity")}
	layout:=e.sequenceLayout(receiver)
	value,expected:=layout.method(name,receiver.typ)
	if !types.Equal(t,expected)||expected==nil{return term{},unsupported(n,"unsupported sequence method "+name)}
	return e.result(t,value,receiver.safe),nil
}

func(l sequenceMetadata)method(name string,receiver *types.Type)(string,*types.Type){
	switch name{
	case "shape":
		t,_:=types.Apply(types.Array,types.I64)
		return l.shape,t
	case "rank":return l.rank,types.I64
	case "len":
		if receiver.Kind()!=types.Array{return "",nil}
		return app("seq.len",l.data),types.I64
	case "size":return app("seq.len",l.data),types.I64
	case "flatten":return l.data,l.dataType
	default:return "",nil
	}
}
