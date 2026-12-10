package typecheck

import(
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func nominalHeader(stmt ast.Statement)(token.Token,types.Kind,bool){
	switch n:=stmt.(type){
	case *ast.StructStatement:return n.Name,types.Struct,len(n.TypeParameters)==0
	case *ast.EnumStatement:return n.Name,types.Enum,len(n.TypeParameters)==0
	default:return token.Token{},types.Invalid,false
	}
}
func nominalGroupEnd(nodes []ast.Statement,start int)int{
	i:=start
	for ;i<len(nodes);i++{
		if _,_,ok:=nominalHeader(nodes[i]);!ok{break}
	}
	return i
}

// Reserve before resolving layouts so self/mutual references retain the
// exact same descriptor identity. Non-type statements and generic
// declarations delimit this first implementation's declaration groups:
// earlier aliases/imports remain visible and lexical order is unchanged.
func(c *checker) nominalGroup(nodes []ast.Statement)*types.Type{
	var group types.NominalGroup
	layouts:=make([]*types.Type,len(nodes))
	before:=len(c.result.Diagnostics)
	for i,stmt:=range nodes{
		name,kind,_:=nominalHeader(stmt)
		if !c.typeNameAvailable(name){continue}
		layout,err:=group.Reserve(name.Literal,kind)
		if err!=nil{c.errorAt(name.Span,"%s",err);continue}
		layouts[i]=layout
		c.declaredTypes[name.Literal]=layout
		c.ownedNominals[layout.NominalIdentity()]=true
	}
	if len(c.result.Diagnostics)!=before{return nil}
	for i,stmt:=range nodes{
		var err error
		switch n:=stmt.(type){
		case *ast.StructStatement:
			fields:=make([]types.Field,len(n.Fields))
			for j,f:=range n.Fields{fields[j]=types.Field{Name:f.Name.Literal,Type:c.annotation(f.Type)}}
			err=group.DefineStruct(layouts[i],fields)
		case *ast.EnumStatement:
			variants:=make([]types.Variant,len(n.Variants))
			for j,v:=range n.Variants{variants[j]=types.Variant{Name:v.Name.Literal,Payload:c.annotationArguments(v.Payload)}}
			err=group.DefineEnum(layouts[i],variants)
		}
		if err!=nil{c.errorAt(stmt.Span(),"%s",err)}
		c.note(stmt,types.UnitType)
	}
	if len(c.result.Diagnostics)!=before{return nil}
	if err:=group.Seal();err!=nil{
		c.errorAt(nodes[0].Span(),"%s",err)
		return nil
	}
	return types.UnitType
}
