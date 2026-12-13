package typecheck

import(
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func nominalHeader(stmt ast.Statement)(token.Token,types.Kind,[]*ast.TypeExpression){
	switch n:=stmt.(type){
	case *ast.StructStatement:return n.Name,types.Struct,n.TypeParameters
	case *ast.EnumStatement:return n.Name,types.Enum,n.TypeParameters
	default:return token.Token{},types.Invalid,nil
	}
}

type nominalReservations struct{
	closed types.NominalGroup
	generic types.GenericNominalGroup
	layouts []nominalReservation
}
type nominalReservation struct{
	layout *types.Type
	generic genericReservation
}

// All nominal names in one declaration group are reserved before
// checking any field. Closed and generic reservations are private until
// joint sealing proves termination and finite inhabitance.
func(c *checker)nominalGroup(nodes []ast.Statement)*types.Type{
	before:=len(c.result.Diagnostics)
	reserved:=c.reserveNominalGroup(nodes)
	if len(c.result.Diagnostics)!=before{return nil}
	aliases,cycle:=ast.OrderForwardAliases(nodes)
	if cycle!=nil{c.errorAt(cycle.Span(),"cyclic transparent alias dependency: %s",cycle.Name.Literal);return nil}
	for _,alias:=range aliases{c.note(alias,c.typeAlias(alias))}
	if len(c.result.Diagnostics)!=before{return nil}
	for i,stmt:=range nodes{
		if _,ok:=stmt.(*ast.TypeAliasStatement);ok{continue}
		c.defineNominalReservation(reserved,stmt,reserved.layouts[i])
		c.note(stmt,types.UnitType)
	}
	if len(c.result.Diagnostics)!=before{return nil}
	if err:=types.SealNominalGroups(&reserved.closed,&reserved.generic);err!=nil{
		c.errorAt(nodes[0].Span(),"%s",err)
		return nil
	}
	return types.UnitType
}

func(c *checker)reserveNominalGroup(nodes []ast.Statement)*nominalReservations{
	r:=&nominalReservations{layouts:make([]nominalReservation,len(nodes))}
	// Reserve all names before parameters are declared; a parameter must
	// not shadow another declaration in the same recursive group.
	names:=make(map[string]bool)
	for _,stmt:=range nodes{
		name,_,_:=nominalHeader(stmt)
		if alias,ok:=stmt.(*ast.TypeAliasStatement);ok{name=alias.Name}
		if !c.typeNameAvailable(name){continue}
		if names[name.Literal]{
			c.errorAt(name.Span,"duplicate or reserved type name %s",name.Literal)
			continue
		}
		names[name.Literal]=true
	}
	if len(names)!=len(nodes){return r}
	for _,stmt:=range nodes {
		if alias,ok:=stmt.(*ast.TypeAliasStatement);ok {
			for _,param:=range alias.TypeParameters {
				if names[param.Token.Literal] { c.errorAt(param.Span(),"type parameter %s cannot shadow a declared type",param.Token.Literal) }
			}
		}
	}
	for i,stmt:=range nodes{
		if _,ok:=stmt.(*ast.TypeAliasStatement);ok{continue}
		r.layouts[i]=c.reserveNominal(r,stmt,names)
	}
	return r
}

func(c *checker)reserveNominal(r *nominalReservations,stmt ast.Statement,names map[string]bool)nominalReservation{
	name,kind,params:=nominalHeader(stmt)
	if len(params)!=0{return nominalReservation{generic:c.reserveGeneric(&r.generic,name,kind,params,names)}}
	layout,err:=r.closed.Reserve(name.Literal,kind)
	if err!=nil{c.errorAt(name.Span,"%s",err);return nominalReservation{}}
	c.declaredTypes[name.Literal]=layout
	c.ownedNominals[layout.NominalIdentity()]=true
	return nominalReservation{layout:layout}
}

func(c *checker)defineNominalReservation(r *nominalReservations,stmt ast.Statement,entry nominalReservation){
	if entry.generic.decl!=nil{
		c.defineGenericReservation(&r.generic,stmt,entry.generic)
		return
	}
	var err error
	switch n:=stmt.(type){
	case *ast.StructStatement:err=r.closed.DefineStruct(entry.layout,c.nominalFields(n))
	case *ast.EnumStatement:err=r.closed.DefineEnum(entry.layout,c.nominalVariants(n))
	}
	if err!=nil{c.errorAt(stmt.Span(),"%s",err)}
}

func(c *checker)nominalFields(n *ast.StructStatement)[]types.Field{
	fields:=make([]types.Field,len(n.Fields))
	for i,f:=range n.Fields{fields[i]=types.Field{Name:f.Name.Literal,Type:c.annotation(f.Type)}}
	return fields
}
func(c *checker)nominalVariants(n *ast.EnumStatement)[]types.Variant{
	variants:=make([]types.Variant,len(n.Variants))
	for i,v:=range n.Variants{variants[i]=types.Variant{Name:v.Name.Literal,Payload:c.annotationArguments(v.Payload)}}
	return variants
}
