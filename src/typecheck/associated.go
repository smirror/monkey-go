package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Associated declarations are immutable lexical bindings keyed by nominal
// declaration identity. For generic owners, the inherited binders precede
// function-local binders in the ordinary quantified callable.
func (c *checker) associatedDeclaration(node *ast.LetStatement, ret *returns) *types.Type {
	family := c.genericTypes[node.AssociatedType.Token.Literal]
	var layout *types.Type
	if family != nil {
		layout, _ = family.Apply(family.Parameters()...)
	} else {
		layout = c.annotation(node.AssociatedType)
	}
	if layout == nil {
		return nil
	}
	identity := layout.NominalIdentity()
	if identity == "" || !c.ownedNominals[identity] {
		c.errorAt(node.AssociatedType.Span(), "associated member requires a locally declared nominal type")
		return nil
	}
	if family == nil && !types.Concrete(layout) {
		c.errorAt(node.AssociatedType.Span(), "associated member requires a closed nominal type or an inherent generic owner")
		return nil
	}
	name := node.AssociatedName.Literal
	key := methodKey{identity, name}
	if c.associated[key] != 0 {
		c.errorAt(node.AssociatedName.Span, "duplicate associated member %s", name)
		return nil
	}
	if layout.Kind() == types.Enum {
		if _, _, ok := layout.VariantIndex(name); ok {
			c.errorAt(node.AssociatedName.Span, "associated member conflicts with variant %s", name)
			return nil
		}
	}
	if name == "parse" && types.RuntimeNumeric(types.ScalarBase(layout)) {
		c.errorAt(node.AssociatedName.Span, "associated member conflicts with numeric parse")
		return nil
	}
	var explicit bool
	if !node.Constant {
		fn, ok := node.Value.(*ast.FunctionLiteral)
		if !ok {
			c.errorAt(node.Span(), "associated function requires a callable declaration")
			return nil
		}
		explicit = len(fn.TypeParameters) != 0
		// Associated functions have no implicit receiver and use the same
		// checked eager/by-name calling convention as ordinary functions.
		// Member-mode reconciliation rebuilds argument frames after checking.
	}
	c.associated[key] = c.binding(node.Name)
	c.result.associatedOwners[node]=identity
	typ := c.let(node, ret)
	if !node.Constant && !explicit && typ.Kind() == types.Quantified {
		c.errorAt(node.Span(), "associated function requires a closed signature or explicit type parameters")
		return nil
	}
	return typ
}

func (c *checker) associatedMember(field *ast.FieldExpression, qualifier *ast.TypeExpression) (*types.Type, bool) {
	source,failed:=c.resolveAssociatedSource(qualifier)
	if failed {return nil,true}
	if source.identity=="" {return nil,false}
	typ,id:=c.lookupAssociated(field,source)
	if typ==nil {return nil,false}
	args:=source.args
	if !source.appliedAlias && len(qualifier.Arguments)!=0 {
		layout:=c.annotation(qualifier)
		if layout==nil {return nil,true}
		args=layout.Arguments()
	}
	return c.specializeAssociated(field,typ,id,args)
}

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
		if aliasTarget.NominalIdentity()=="" {return source,false}
		layout=c.annotation(qualifier)
		if layout==nil {return source,true}
		source.appliedAlias=true
	}
	if family!=nil {source.identity=family.ID()} else if layout!=nil {
		source.identity=layout.NominalIdentity()
		source.args=layout.Arguments()
	}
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

func (c *checker) specializeAssociated(field *ast.FieldExpression,typ *types.Type,id semantic.BindingID,args []*types.Type)(*types.Type,bool){
	if len(args) == 0 {
		return typ, true
	}
	// Recursive calls see a provisional rigid signature. Explicit owner
	// arguments may only select that same instantiation.
	if recursive, ok := c.activeGenericCalls[id]; ok {
		if len(recursive.vars) < len(args) {
			c.errorAt(field.Span(), "invalid associated owner type arguments")
			return nil, true
		}
		for i, arg := range args {
			if c.solver.Resolve(arg).ID() != recursive.vars[i] {
				c.errorAt(field.Span(), "recursive associated calls must preserve owner type arguments")
				return nil, true
			}
		}
		return typ, true
	}
	if typ.Kind() != types.Quantified {
		// Constants independent of owner parameters have one closed value.
		if typ.Kind()!=types.Function{return typ,true}
		c.errorAt(field.Span(), "associated member has no generic owner signature")
		return nil, true
	}
	vars := typ.BoundVariables()
	if len(vars) < len(args) {
		c.errorAt(field.Span(), "invalid associated owner type arguments")
		return nil, true
	}
	sub := make(map[types.ID]*types.Type, len(args))
	for i, arg := range args {
		sub[vars[i].ID()] = arg
	}
	body := types.Substitute(typ.Arguments()[0], sub)
	if len(vars) == len(args) {
		// A value reference to a concrete owner must carry a specialization,
		// not expose the original polymorphic closure as a monomorphic value.
		c.result.specializedValues[field] = body
		return body, true
	}
	remaining, err := types.Quantify(vars[len(args):], body)
	if err != nil {
		c.errorAt(field.Span(), "cannot specialize associated function: %s", err.Error())
		return nil, true
	}
	return remaining, true
}

func (l interpreterLowering) associatedIdentifier(field *ast.FieldExpression, id semantic.BindingID) *ast.Identifier {
	symbol := l.result.Analysis.Bindings[id].Symbol
	tok := field.Name
	tok.Literal = symbol.Name
	out := &ast.Identifier{Token: tok, Value: symbol.Name, Context: symbol.Context}
	ast.SetSpan(out, field.Span())
	return out
}
