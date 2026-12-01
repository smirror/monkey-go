package typecheck

import (
	"monkey-go/ast"
	"monkey-go/types"
)

func (c *checker) explicitCall(node *ast.CallExpression, index *ast.IndexExpression, ret *returns) *types.Type {
	name, ok := index.Left.(*ast.Identifier)
	if !ok {
		c.errorAt(index.Span(), "explicit type arguments require a named generic function")
		return nil
	}
	id := c.result.Analysis.References[name].Binding
	s, found := c.schemes[id]
	if !found {
		s, found = c.activeGenericCalls[id]
	}
	if !found {
		s, found = schemeFromQuantified(c.solver.Resolve(c.bindings[id]))
	}
	if !found || !s.explicit {
		c.errorAt(index.Span(), "explicit type arguments require declared generic parameters")
		return nil
	}
	if len(index.TypeArguments) != len(s.vars) {
		c.errorAt(index.Span(), "wrong number of type arguments: got %d, want %d", len(index.TypeArguments), len(s.vars))
		return nil
	}
	replacements := make(map[types.ID]*types.Type, len(s.vars))
	for i, arg := range index.TypeArguments {
		typ := c.annotation(arg)
		if typ == nil {
			return nil
		}
		replacements[s.vars[i]] = typ
	}
	if _, recursive := c.activeGenericCalls[id]; recursive {
		for id, arg := range replacements {
			if arg.ID() != id {
				c.errorAt(index.Span(), "recursive calls must preserve the current type arguments")
				return nil
			}
		}
	}
	fn := substitute(c.solver.Resolve(s.typ), replacements)
	c.note(name, fn)
	c.note(index, fn)
	return c.callFunction(node, fn, ret)
}
