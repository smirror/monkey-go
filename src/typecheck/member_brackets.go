package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Commit only the chosen alternative's diagnostics and captures. The
// other syntax is not part of execution or generic capture analysis.
func (c *checker) chooseMemberBracket(index *ast.IndexExpression, typeArguments bool) bool {
	alternatives:=c.result.Analysis.MemberBrackets[index]
	if alternatives==nil {return true}
	reports:=alternatives.ValueDiagnostics
	if typeArguments {reports=alternatives.TypeDiagnostics}
	if len(reports)!=0 {
		c.result.Diagnostics=append(c.result.Diagnostics,reports...)
		return false
	}
	if !typeArguments {alternatives.InstallValueCaptures(c.result.Analysis)}
	return true
}

func (c *checker) memberBracketCall(node *ast.CallExpression,index *ast.IndexExpression,ret *returns) *types.Type {
	// A member's actual checked type determines whether brackets specialize
	// a callable or index a collection. Evaluate/check that receiver once.
	field,ok:=index.Left.(*ast.FieldExpression)
	if !ok{return c.bindingBracketCall(node,index,ret)}
	if c.tensorZerosMember(field){return c.tensorZerosCall(node,index,ret)}
	if c.tensorNarrowMember(field){return c.tensorNarrowCall(node,index,ret)}
	if qualifier, chosen := c.typeMemberQualifier(field); chosen {
		if typ, ok := c.associatedMember(field, qualifier); ok {
			if typ == nil || !c.chooseMemberBracket(index, true) { return nil }
			fn := c.specializeScheme(index, schemeFromQuantified(typ), false)
			if fn == nil { return nil }
			c.result.Analysis.TypeApplications[index] = true
			c.note(index, fn)
			return c.callFunction(node, fn, ret)
		}
	}
	owner:=c.expression(field.Left,nil,ret)
	if owner.Kind()==types.Never||owner==nil{return owner}
	if id,method:=c.lookupMethod(owner,field.Name.Literal);id!=0||method.Signature!=nil{
		if !c.chooseMemberBracket(index,true){return nil}
		if id!=0{return c.userMethodCall(node,field,owner,id,index,ret)}
		return c.importedMethodCall(node,field,owner,method,index,ret)
	}
	_,receiver,present:=owner.FieldIndex(field.Name.Literal)
	if !present{c.errorAt(field.Name.Span,"unknown field %s on %s",field.Name.Literal,Display(owner));return nil}
	c.note(field,receiver)
	if receiver.Kind()==types.Function || receiver.Kind()==types.Quantified {
		if !c.chooseMemberBracket(index,true) {return nil}
		fn:=c.specializeScheme(index,schemeFromQuantified(receiver),false)
		if fn==nil {return nil}
		c.result.Analysis.TypeApplications[index]=true
		c.note(index,fn)
		return c.callFunction(node,fn,ret)
	}
	if !c.chooseMemberBracket(index,false) {return nil}
	fn:=c.note(index,c.subscriptCollection(index,receiver,ret))
	return c.callFunction(node,fn,ret)
}
func (c *checker) bindingBracketCall(node *ast.CallExpression,index *ast.IndexExpression,ret *returns)*types.Type{
	name:=index.Left.(*ast.Identifier)
	typ:=c.read(name)
	generic:=typ.Kind()==types.Quantified
	if !c.chooseMemberBracket(index,generic){return nil}
	if generic {
		c.result.Analysis.TypeApplications[index]=true
		return c.explicitCall(node,index,ret)
	}
	c.note(name,typ)
	return c.callFunction(node,c.note(index,c.subscriptCollection(index,typ,ret)),ret)
}
