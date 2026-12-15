package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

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
	switch typ.Kind() {
	case types.Quantified, types.Function:
		return c.associatedCallable(field, source.layout, typ, id)
	default:
		return c.associatedConstant(field, source.layout, typ), true
	}
}

func (c *checker) associatedConstant(field *ast.FieldExpression, layout, typ *types.Type) *types.Type {
	if types.Concrete(typ) {
		return typ
	}
	value := layout.SpecializeConstant(typ)
	if value == nil {
		c.errorAt(field.Span(), "associated constant requires explicit owner type arguments")
	}
	return value
}

func (c *checker) associatedCallable(field *ast.FieldExpression, layout, typ *types.Type, id semantic.BindingID) (*types.Type, bool) {
	if layout == nil {
		if typ.RequiresOwner() || c.unresolvedRecursiveOwner(id, typ) {
			c.errorAt(field.Span(), "associated function requires explicit owner type arguments")
			return nil, true
		}
		return typ, true
	}
	args := layout.Arguments()
	if len(args) == 0 {
		return typ, true
	}
	c.result.associatedLayouts[field] = layout
	if active, ok := c.activeGenericCalls[id]; ok {
		return c.recursiveAssociated(field, active, args), true
	}
	return c.specializeAssociated(field, typ, args), true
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

// A recursive call sees the provisional signature and must retain every
// inherited type argument.
func (c *checker) recursiveAssociated(field *ast.FieldExpression, active scheme, args []*types.Type) *types.Type {
	if len(active.vars) < len(args) {
		c.errorAt(field.Span(), "invalid associated owner type arguments")
		return nil
	}
	for i, arg := range args {
		if c.solver.Resolve(arg).ID() != active.vars[i] {
			c.errorAt(field.Span(), "recursive associated calls must preserve owner type arguments")
			return nil
		}
	}
	return c.solver.Resolve(active.typ)
}

func (c *checker) specializeAssociated(field *ast.FieldExpression, typ *types.Type, args []*types.Type) *types.Type {
	if typ.Kind() != types.Quantified {
		c.errorAt(field.Span(), "associated member has no generic owner signature")
		return nil
	}
	vars := typ.BoundVariables()
	if len(vars) < len(args) {
		c.errorAt(field.Span(), "invalid associated owner type arguments")
		return nil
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
		return body
	}
	remaining, err := types.Quantify(vars[len(args):], body)
	if err != nil {
		c.errorAt(field.Span(), "cannot specialize associated function: %s", err.Error())
		return nil
	}
	c.result.specializedValues[field] = remaining
	return remaining
}
