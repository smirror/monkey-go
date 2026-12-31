package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
)

func (c *checker) explicitCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	fn := c.explicitSignature(index, ret)
	if fn == nil {
		return nil
	}
	c.note(index, fn)
	return c.callFunction(node, fn, ret)
}

func (c *checker) explicitSignature(index *ast.IndexExpression, ret *returns) *types.Type {
	if name, ok := index.Left.(*ast.Identifier); ok {
		id := c.result.Analysis.References[name].Binding
		s, recursive := c.explicitScheme(id)
		return c.specializeScheme(index, s, recursive)
	}
	// Evaluate the callee's type once, before argument checking. Do not
	// implicitly unwrap a potentially missing array or map element.
	poly := c.solver.Resolve(c.expression(index.Left, nil, ret))
	if poly == nil || poly.Kind() == types.Never {
		return poly
	}
	if poly.Kind() != types.Quantified {
		c.errorAt(index.Span(), "explicit type arguments require a generic callable, got %s%s", Display(poly), callHint(poly))
		return nil
	}
	c.result.polymorphicSources[index.Left] = poly
	return c.specializeScheme(index, schemeFromQuantified(poly), false)
}

// Member and bare-name calls share the same quantified binder rules.
func (c *checker) specializeScheme(index *ast.IndexExpression, s scheme, recursive bool) *types.Type {
	if !s.explicit {
		c.errorAt(index.Span(), "explicit type arguments require declared generic parameters")
		return nil
	}
	// All explicit binders are named and have one source declaration order.
	replacements := make(map[types.ID]*types.Type, len(s.vars))
	free := types.FreeVariables(s.typ)
	if !c.bindTypeArguments(index, s.vars, free, replacements, "type arguments") {
		return nil
	}
	if recursive && !preservesInstantiation(replacements) {
		c.errorAt(index.Span(), "recursive calls must preserve the current type arguments")
		return nil
	}
	c.addConstraintObligations(free, replacements, index.Span())
	fn := substitute(c.solver.Resolve(s.typ), replacements)
	c.note(index.Left, fn)
	return fn
}

func (c *checker) explicitScheme(id semantic.BindingID) (scheme, bool) {
	if s, ok := c.activeGenericCalls[id]; ok {
		return s, true
	}
	if s, ok := c.schemes[id]; ok {
		return s, false
	}
	return schemeFromQuantified(c.solver.Resolve(c.bindings[id])), false
}

func methodLocals(poly *types.Type, receiverArgs map[types.ID]*types.Type) []*types.Type {
	return slices.DeleteFunc(poly.BoundVariables(), func(v *types.Type) bool {
		return receiverArgs[v.ID()] != nil
	})
}

func (c *checker) bindTypeArguments(index *ast.IndexExpression, variables []types.ID, free, replacements map[types.ID]*types.Type, kind string) bool {
	if len(index.TypeArguments) != len(variables) || len(variables) == 0 {
		c.errorAt(index.Span(), "wrong number of %s: got %d, want %d", kind, len(index.TypeArguments), len(variables))
		return false
	}
	for i, arg := range index.TypeArguments {
		typ := c.genericArgument(arg, free[variables[i]].IsNatural())
		if typ == nil {
			return false
		}
		replacements[variables[i]] = typ
	}
	return true
}

func preservesInstantiation(replacements map[types.ID]*types.Type) bool {
	for id, arg := range replacements {
		if arg.ID() != id {
			return false
		}
	}
	return true
}
