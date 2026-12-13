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
		for _, p := range fn.Parameters {
			if p.ByName {
				c.errorAt(p.Span(), "associated function parameters must be eager")
				return nil
			}
		}
	}
	c.associated[key] = c.binding(node.Name)
	typ := c.let(node, ret)
	if !node.Constant && !explicit && typ.Kind() == types.Quantified {
		c.errorAt(node.Span(), "associated function requires a closed signature or explicit type parameters")
		return nil
	}
	return typ
}

func (c *checker) associatedMember(field *ast.FieldExpression, qualifier *ast.TypeExpression) (*types.Type, bool) {
	if qualifier == nil || qualifier.Qualifier.Literal != "" {
		return nil, false
	}
	var identity types.ID
	var args []*types.Type
	family := c.genericTypes[qualifier.Token.Literal]
	if family != nil {
		identity = family.ID()
	} else {
		layout := c.declaredTypes[qualifier.Token.Literal]
		if layout == nil {
			return nil, false
		}
		identity = layout.NominalIdentity()
		args = layout.Arguments()
	}
	id := c.associated[methodKey{identity, field.Name.Literal}]
	if id == 0 {
		return nil, false
	}
	if len(qualifier.Arguments) != 0 {
		layout := c.annotation(qualifier)
		if layout == nil {
			return nil, true
		}
		args = layout.Arguments()
	}
	c.result.associatedValues[field] = id
	typ := c.solver.Resolve(c.bindings[id])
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
