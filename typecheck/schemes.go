package typecheck

import (
	"monkey-go/ast"
	"monkey-go/semantic"
	"monkey-go/types"
	"slices"
)

type scheme struct {
	typ *types.Type
	vars []types.ID
	explicit bool // vars follow source declaration order
}

// Only direct immutable function values are generalized. Captured variables
// stay monomorphic; mutable bindings and arbitrary call results are excluded.
func (c *checker) generalize(node *ast.FunctionLiteral, id semantic.BindingID, typ *types.Type) *types.Type {
	free := freeVariables(c.solver.Resolve(typ))
	// An inner inferred function may mention an outer explicit parameter;
	// that universally quantified identity belongs to the enclosing scheme.
	for v := range free {
		if c.solver.IsRigid(v) {
			delete(free, v)
		}
	}
	frame := c.result.Analysis.Frames[c.result.Analysis.Functions[node]]
	for captured := range frame.Captures {
		if captured == id {
			continue
		}
		// A captured quantified value may still have free outer variables.
		// Its bound variables are excluded, but its free ones are not.
		for v := range freeVariables(c.solver.Resolve(c.bindings[captured])) {
			delete(free, v)
		}
	}
	if len(free) == 0 {
		return c.solver.Resolve(typ)
	}
	vars := make([]types.ID, 0, len(free))
	for id := range free {
		vars = append(vars, id)
	}
	slices.Sort(vars)
	s := scheme{typ: c.solver.Resolve(typ), vars: vars}
	poly := s.quantified()
	if poly == nil {
		c.errorAt(node.Span(), "cannot generalize function type")
		return nil
	}
	c.schemes[id] = s
	c.rememberScheme(id, s)
	return poly
}

func (c *checker) rememberScheme(id semantic.BindingID, s scheme) {
	c.result.Quantified[id] = slices.Clone(s.vars)
	for _, v := range s.vars {
		c.generalized[v] = true
	}
}

func freeVariables(typ *types.Type) map[types.ID]bool {
	result := make(map[types.ID]bool)
	for id := range types.FreeVariables(typ) {
		result[id] = true
	}
	return result
}

func (c *checker) hasUnbound(typ *types.Type) bool {
	if typ == nil {
		return true
	}
	for variable := range freeVariables(typ) {
		if !c.generalized[variable] {
			return true
		}
	}
	return false
}

func (s scheme) quantified() *types.Type {
	free := types.FreeVariables(s.typ)
	vars := make([]*types.Type, len(s.vars))
	for i, id := range s.vars {
		vars[i] = free[id]
	}
	poly, _ := types.Quantify(vars, s.typ)
	return poly
}

func schemeFromQuantified(typ *types.Type) (scheme, bool) {
	if typ.Kind() != types.Quantified {
		return scheme{}, false
	}
	vars := typ.BoundVariables()
	explicit := true
	for _, v := range vars {
		explicit = explicit && v.VariableName() != ""
	}
	return scheme{typ: typ.Arguments()[0], vars: variableIDs(vars), explicit: explicit}, true
}

func substitute(typ *types.Type, replacements map[types.ID]*types.Type) *types.Type {
	return types.Substitute(typ, replacements)
}
