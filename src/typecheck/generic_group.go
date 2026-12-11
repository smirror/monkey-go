package typecheck

import(
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func genericNominalHeader(stmt ast.Statement)(token.Token,types.Kind,[]*ast.TypeExpression){
	switch n:=stmt.(type){
	case *ast.StructStatement:return n.Name,types.Struct,n.TypeParameters
	case *ast.EnumStatement:return n.Name,types.Enum,n.TypeParameters
	default:return token.Token{},types.Invalid,nil
	}
}
func genericGroupEnd(nodes []ast.Statement,start int)int{
	i:=start
	for ;i<len(nodes);i++{
		if _,_,params:=genericNominalHeader(nodes[i]);len(params)==0{break}
	}
	return i
}

type genericReservation struct{
	decl *types.Nominal
	params []*types.Type
}

func(c *checker) genericNominalGroup(nodes []ast.Statement)*types.Type{
	var group types.GenericNominalGroup
	reserved:=make([]genericReservation,len(nodes))
	before:=len(c.result.Diagnostics)
	for i,stmt:=range nodes{
		name,kind,syntax:=genericNominalHeader(stmt)
		if !c.typeNameAvailable(name){continue}
		restore:=c.enterTypeParameterScope()
		params:=c.nominalParameters(syntax)
		restore()
		if len(params)!=len(syntax){continue}
		decl,err:=group.Reserve(name.Literal,kind,params)
		if err!=nil{c.errorAt(name.Span,"%s",err);continue}
		reserved[i]=genericReservation{decl,params}
		c.genericTypes[name.Literal]=decl
		c.ownedNominals[decl.ID()]=true
	}
	if len(c.result.Diagnostics)!=before{return nil}
	for i,stmt:=range nodes{
		c.defineGenericReservation(&group,stmt,reserved[i])
		c.note(stmt,types.UnitType)
	}
	if len(c.result.Diagnostics)!=before{return nil}
	if err:=group.Seal();err!=nil{
		c.errorAt(nodes[0].Span(),"%s",err)
		return nil
	}
	return types.UnitType
}

func(c *checker) defineGenericReservation(group *types.GenericNominalGroup,stmt ast.Statement,r genericReservation){
	restore:=c.enterTypeParameterScope();defer restore()
	for _,p:=range r.params{
		c.typeNames[p.VariableName()]=p
		c.activeRigids[p.ID()]=true
	}
	var err error
	switch n:=stmt.(type){
	case *ast.StructStatement:
		fields:=make([]types.Field,len(n.Fields))
		for i,f:=range n.Fields{fields[i]=types.Field{Name:f.Name.Literal,Type:c.annotation(f.Type)}}
		err=group.DefineStruct(r.decl,fields)
	case *ast.EnumStatement:
		variants:=make([]types.Variant,len(n.Variants))
		for i,v:=range n.Variants{variants[i]=types.Variant{Name:v.Name.Literal,Payload:c.annotationArguments(v.Payload)}}
		err=group.DefineEnum(r.decl,variants)
	}
	if err!=nil{c.errorAt(stmt.Span(),"%s",err)}
}
