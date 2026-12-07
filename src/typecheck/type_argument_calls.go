package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"strings"
)

func (c *checker) explicitCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	fn := c.explicitSignature(index)
	if fn == nil {
		return nil
	}
	c.note(index, fn)
	return c.callFunction(node, fn, ret)
}

func (c *checker) explicitSignature(index *ast.IndexExpression) *types.Type {
	name, ok := index.Left.(*ast.Identifier)
	if !ok {
		c.errorAt(index.Span(), "explicit type arguments require a named generic function")
		return nil
	}
	id := c.result.Analysis.References[name].Binding
	s, recursive := c.explicitScheme(id)
	return c.specializeScheme(index,s,recursive)
}

// Member and bare-name calls share the same quantified binder rules.
func (c *checker) specializeScheme(index *ast.IndexExpression,s scheme,recursive bool) *types.Type {
	if !s.explicit {
		c.errorAt(index.Span(), "explicit type arguments require declared generic parameters")
		return nil
	}
	vars := types.FreeVariables(c.solver.Resolve(s.typ))
	var named []types.ID
	for _, id := range s.vars {
		if v:=vars[id]; v!=nil && strings.HasPrefix(v.VariableName(),"$impl$") { continue }
		named=append(named,id)
	}
	if len(named)==0 {
		c.errorAt(index.Span(),"explicit type arguments require named generic parameters")
		return nil
	}
	replacements := c.explicitReplacements(index, named)
	if replacements == nil { return nil }
	for _, id := range s.vars {
		if _, ok:=replacements[id]; ok { continue }
		if recursive { replacements[id]=vars[id] } else { replacements[id]=types.FreshVariable() }
	}
	if recursive && !preservesInstantiation(replacements) {
		c.errorAt(index.Span(), "recursive calls must preserve the current type arguments")
		return nil
	}
	c.addConstraintObligations(types.FreeVariables(s.typ),replacements,index.Span())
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

func (c *checker) explicitReplacements(index *ast.IndexExpression, variables []types.ID) map[types.ID]*types.Type {
	if len(index.TypeArguments) != len(variables) {
		c.errorAt(index.Span(), "wrong number of type arguments: got %d, want %d", len(index.TypeArguments), len(variables))
		return nil
	}
	replacements := make(map[types.ID]*types.Type, len(variables))
	for i, arg := range index.TypeArguments {
		typ := c.annotation(arg)
		if typ == nil {
			return nil
		}
		replacements[variables[i]] = typ
	}
	return replacements
}

func preservesInstantiation(replacements map[types.ID]*types.Type) bool {
	for id, arg := range replacements {
		if arg.ID() != id {
			return false
		}
	}
	return true
}
