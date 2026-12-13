package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// An associated declaration is a normal immutable lexical binding keyed by
// its checked nominal identity, rather than by the spelling of the owner.
func(c *checker) associatedDeclaration(node *ast.LetStatement,ret *returns)*types.Type{
	layout:=c.annotation(node.AssociatedType)
	if layout==nil{return nil}
	if !types.Concrete(layout)||!c.ownedNominals[layout.ID()]{
		c.errorAt(node.AssociatedType.Span(),"associated member requires a locally declared closed nominal type")
		return nil
	}
	name:=node.AssociatedName.Literal
	key:=methodKey{layout.ID(),name}
	if c.associated[key]!=0{
		c.errorAt(node.AssociatedName.Span,"duplicate associated member %s",name)
		return nil
	}
	if layout.Kind()==types.Enum{
		if _,_,ok:=layout.VariantIndex(name);ok{
			c.errorAt(node.AssociatedName.Span,"associated member conflicts with variant %s",name)
			return nil
		}
	}
	if name=="parse"&&types.RuntimeNumeric(types.ScalarBase(layout)){
		c.errorAt(node.AssociatedName.Span,"associated member conflicts with numeric parse")
		return nil
	}
	if !node.Constant{
		fn,ok:=node.Value.(*ast.FunctionLiteral)
		if !ok{
			c.errorAt(node.Span(),"associated member requires a function")
			return nil
		}
		for _,p:=range fn.Parameters{
			if p.ByName{
				c.errorAt(p.Span(),"associated function parameters must be eager")
				return nil
			}
		}
	}
	c.associated[key]=c.binding(node.Name)
	return c.let(node,ret)
}

func(c *checker) associatedMember(field *ast.FieldExpression,qualifier *ast.TypeExpression)(*types.Type,bool){
	if qualifier==nil||len(qualifier.Arguments)!=0{return nil,false}
	var layout *types.Type
	var namespaces []*types.Type
	if qualifier.Qualifier.Literal!=""{
		entry,ok:=c.moduleType(qualifier);if !ok{return nil,true}
		layout=entry.Closed
		namespaces=[]*types.Type{c.solver.Resolve(c.bindings[c.result.Analysis.TypeQualifiers[qualifier]])}
	}else{
		layout=c.declaredTypes[qualifier.Token.Literal]
		for _,ns:=range c.moduleImports{namespaces=append(namespaces,ns)}
	}
	if layout==nil{return nil,false}
	id:=c.associated[methodKey{layout.ID(),field.Name.Literal}]
	if id!=0{
		c.result.associatedValues[field]=id
		return c.solver.Resolve(c.bindings[id]),true
	}
	for _,ns:=range namespaces{
		for _,member:=range ns.PublicModuleMembers().Associated{
			if types.Equal(member.Owner,layout)&&member.Name==field.Name.Literal{
				c.result.importedAssociated[field]=layout
				return member.Type,true
			}
		}
	}
	return nil,false
}

func(l interpreterLowering) associatedIdentifier(field *ast.FieldExpression,id semantic.BindingID)*ast.Identifier{
	symbol:=l.result.Analysis.Bindings[id].Symbol
	tok:=field.Name
	tok.Literal=symbol.Name
	out:=&ast.Identifier{Token:tok,Value:symbol.Name,Context:symbol.Context}
	ast.SetSpan(out,field.Span())
	return out
}
