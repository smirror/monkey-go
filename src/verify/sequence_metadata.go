package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Matrix layout stores dimensions separately from the row-major sequence.
// Shape/size/flatten must use that layout, including empty axes.
func(e *encoder)matrixSequenceMethod(n ast.Node,name string,receiver term,args []term,t *types.Type)(term,error){
	if len(args)!=0{return term{},unsupported(n,"unsupported matrix method "+name)}
	l:=e.layouts[receiver.typ.ID()]
	rows,cols,data:=l.field(0,0,receiver.value),l.field(0,1,receiver.value),l.field(0,2,receiver.value)
	switch name{
	case "shape":
		if isShapeType(t){return e.result(t,app("seq.++",app("seq.unit",rows),app("seq.unit",cols)),receiver.safe),nil}
	case "rank":
		if types.Equal(t,types.I64){return e.result(t,"2",receiver.safe),nil}
	case "size":
		if types.Equal(t,types.I64){return e.result(t,app("seq.len",data),receiver.safe),nil}
	case "flatten":
		if types.Equal(t,l.variants[0][2]){return e.result(t,data,receiver.safe),nil}
	}
	return term{},unsupported(n,"unsupported matrix method "+name)
}
