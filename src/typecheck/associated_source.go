package typecheck

import (
 "monkey-go/src/ast"
 "monkey-go/src/semantic"
 "monkey-go/src/types"
)

type associatedSource struct{
	identity types.ID
	args []*types.Type
	imports []*types.Type
	appliedAlias bool
}

func (c *checker) resolveAssociatedSource(qualifier *ast.TypeExpression)(associatedSource,bool){
	if qualifier==nil {return associatedSource{},false}
	family,layout,aliasTarget,imports,failed:=c.associatedQualifier(qualifier)
	source:=associatedSource{imports:imports}
	if failed {return source,true}
	if aliasTarget!=nil {
		return c.resolveAssociatedAlias(source,qualifier,aliasTarget)
	}
	if family!=nil {source.identity=family.ID()} else if layout!=nil {
		source.identity=layout.NominalIdentity()
		source.args=layout.Arguments()
	}
	return source,false
}

func(c *checker) resolveAssociatedAlias(source associatedSource,qualifier *ast.TypeExpression,target *types.Type)(associatedSource,bool){
	if target.NominalIdentity()=="" {return source,false}
	layout:=c.annotation(qualifier)
	if layout==nil{return source,true}
	source.appliedAlias=true
	source.identity=layout.NominalIdentity()
	source.args=layout.Arguments()
	return source,false
}

func (c *checker) associatedQualifier(q *ast.TypeExpression)(*types.Nominal,*types.Type,*types.Type,[]*types.Type,bool){
	if q.Qualifier.Literal!=""{
		entry,ok:=c.moduleType(q)
		if !ok {return nil,nil,nil,nil,true}
		var alias *types.Type
		if entry.Alias!=nil {alias=entry.Alias.Target()}
		namespace:=c.solver.Resolve(c.bindings[c.result.Analysis.TypeQualifiers[q]])
		return entry.Generic,entry.Closed,alias,[]*types.Type{namespace},false
	}
	name:=q.Token.Literal
	var imports []*types.Type
	for _,ns:=range c.moduleImports {imports=append(imports,ns)}
	return c.genericTypes[name],c.declaredTypes[name],c.genericAliases[name].target,imports,false
}

func (c *checker) lookupAssociated(field *ast.FieldExpression,source associatedSource)(*types.Type,semantic.BindingID){
	id:=c.associated[methodKey{source.identity,field.Name.Literal}]
	if id!=0{
		c.result.associatedValues[field]=id
		return c.solver.Resolve(c.bindings[id]),id
	}
	for _,ns:=range source.imports{
		if typ:=importedAssociatedType(ns,source.identity,field.Name.Literal);typ!=nil {
			c.result.importedAssociated[field]=source.identity
			return typ,0
		}
	}
	return nil,0
}

func importedAssociatedType(ns *types.Type,owner types.ID,name string)*types.Type{
	for _,member:=range ns.PublicModuleMembers().Associated{
		if member.Owner==owner && member.Name==name {return member.Type}
	}
	return nil
}

