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
		if !ok||len(fn.TypeParameters)!=0{
			c.errorAt(node.Span(),"generic associated functions are not supported")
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
	typ:=c.let(node,ret)
	if !node.Constant&&typ.Kind()==types.Quantified{
		c.errorAt(node.Span(),"associated functions require a concrete signature")
		return nil
	}
	return typ
}

func(c *checker) associatedMember(field *ast.FieldExpression,qualifier *ast.TypeExpression)(*types.Type,bool){
	if qualifier==nil||qualifier.Qualifier.Literal!=""||len(qualifier.Arguments)!=0{return nil,false}
	layout:=c.declaredTypes[qualifier.Token.Literal]
	if layout==nil{return nil,false}
	id:=c.associated[methodKey{layout.ID(),field.Name.Literal}]
	if id==0{return nil,false}
	c.result.associatedValues[field]=id
	return c.solver.Resolve(c.bindings[id]),true
}

func(l interpreterLowering) associatedIdentifier(field *ast.FieldExpression,id semantic.BindingID)*ast.Identifier{
	symbol:=l.result.Analysis.Bindings[id].Symbol
	tok:=field.Name
	tok.Literal=symbol.Name
	out:=&ast.Identifier{Token:tok,Value:symbol.Name,Context:symbol.Context}
	ast.SetSpan(out,field.Span())
	return out
}
