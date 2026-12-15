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
	c.result.associatedOwners[node] = identity
	if node.Constant && family != nil {
		return c.ownerConstant(node, ret, family)
	}
	typ := c.let(node, ret)
	if !node.Constant && !explicit && typ.Kind() == types.Quantified {
		c.errorAt(node.Span(), "associated function requires a closed signature or explicit type parameters")
		return nil
	}
	return typ
}

func (c *checker) associatedMember(field *ast.FieldExpression, qualifier *ast.TypeExpression) (*types.Type, bool) {
	source, failed := c.resolveAssociatedSource(qualifier)
	if failed {
		return nil, true
	}
	if source.identity == "" {
		return nil, false
	}
	typ, id := c.lookupAssociated(field, source)
	if typ == nil {
		return nil, false
	}
	if !source.appliedAlias && len(qualifier.Arguments) != 0 {
		source.layout = c.annotation(qualifier)
		if source.layout == nil {
			return nil, true
		}
	}
	if typ.Kind() != types.Quantified && typ.Kind() != types.Function {
		if types.Concrete(typ) {
			return typ, true
		}
		value := source.layout.SpecializeConstant(typ)
		if value == nil {
			c.errorAt(field.Span(), "associated constant requires explicit owner type arguments")
		}
		return value, true
	}
	return c.associatedCallable(field, source.layout, typ, id)
}

func (c *checker) associatedCallable(field *ast.FieldExpression, layout, typ *types.Type, id semantic.BindingID) (*types.Type, bool) {
	if layout == nil {
		if typ.RequiresOwner() || c.unresolvedRecursiveOwner(id, typ) {
			c.errorAt(field.Span(), "associated function requires explicit owner type arguments")
			return nil, true
		}
		return typ, true
	}
	if len(layout.Arguments()) != 0 {
		c.result.associatedLayouts[field] = layout
	}
	return c.specializeAssociated(field, typ, id, layout.Arguments())
}

func (c *checker) unresolvedRecursiveOwner(id semantic.BindingID, typ *types.Type) bool {
	active, ok := c.activeGenericCalls[id]
	if !ok {
		return false
	}
	free := types.FreeVariables(typ)
	for _, v := range active.vars {
		if free[v] == nil {
			return true
		}
	}
	return false
}

func (c *checker) specializeAssociated(field *ast.FieldExpression, typ *types.Type, id semantic.BindingID, args []*types.Type) (*types.Type, bool) {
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
	c.result.specializedValues[field] = remaining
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

func (l interpreterLowering) associatedCall(n *ast.CallExpression, field *ast.FieldExpression) *ast.CallExpression {
	if field == nil {
		return nil
	}
	out := *n
	if id := l.result.associatedValues[field]; id != 0 {
		out.Function = l.associatedIdentifier(field, id)
	} else if owner := l.result.importedAssociated[field]; owner != "" {
		callee := *field
		callee.AssociatedOwner = owner
		out.Function = &callee
	} else {
		return nil
	}
	out.CheckedSignature = l.result.callSignatures[n]
	if layout := l.result.AssociatedLayout(field); layout != nil {
		specialized := &ast.SpecializedExpression{Value: out.Function, Signature: out.CheckedSignature, Owner: layout}
		ast.SetSpan(specialized, field.Span())
		out.Function = specialized
	}
	out.Arguments = make([]ast.Expression, len(n.Arguments))
	for i, arg := range n.Arguments {
		out.Arguments[i] = ast.Rewrite(arg, l.node).(ast.Expression)
	}
	return &out
}
