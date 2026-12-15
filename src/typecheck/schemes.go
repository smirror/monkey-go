package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
)

type scheme struct {
	typ      *types.Type
	vars     []types.ID
	explicit bool // ordered by source declarations
}

// Only direct immutable function values are generalized. Captured variables
// stay monomorphic; mutable bindings and arbitrary call results are excluded.
func (c *checker) generalize(node *ast.FunctionLiteral, id semantic.BindingID, typ *types.Type) *types.Type {
	resolved := c.solver.Resolve(typ)
	free := c.generalizableVariables(node, id, resolved)
	if len(free) == 0 {
		return resolved
	}
	vars := make([]types.ID, 0, len(free))
	for id := range free {
		vars = append(vars, id)
	}
	slices.Sort(vars)
	s := scheme{typ: resolved, vars: vars}
	poly := s.quantified()
	if poly == nil {
		c.errorAt(node.Span(), "cannot generalize function type")
		return nil
	}
	c.schemes[id] = s
	c.rememberScheme(id, s)
	return poly
}

func (c *checker) generalizableVariables(node *ast.FunctionLiteral, id semantic.BindingID, typ *types.Type) map[types.ID]bool {
	free := freeVariables(typ)
	c.excludeRigidVariables(free)
	for id := range c.requiredShapes {
		delete(free, id)
	}
	for _, pending := range c.pendingOperators {
		c.excludeOperands(free, pending)
	}
	frame := c.result.Analysis.Frames[c.result.Analysis.Functions[node]]
	for captured := range frame.Captures {
		if captured != id {
			c.excludeCapturedVariables(free, captured)
		}
	}
	return free
}

func (c *checker) excludeRigidVariables(free map[types.ID]bool) {
	for v := range free {
		if c.solver.IsRigid(v) {
			delete(free, v)
		}
	}
}

func (c *checker) excludeCapturedVariables(free map[types.ID]bool, captured semantic.BindingID) {
	// A captured polymorphic signature may still mention an enclosing
	// monomorphic variable. Only its quantified variables are independent.
	for v := range freeVariables(c.solver.Resolve(c.bindings[captured])) {
		delete(free, v)
	}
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

func schemeFromQuantified(typ *types.Type) scheme {
	if typ.Kind() != types.Quantified {
		return scheme{}
	}
	vars := typ.BoundVariables()
	explicit := true
	for _, v := range vars {
		explicit = explicit && v.VariableName() != ""
	}
	return scheme{typ: typ.Arguments()[0], vars: variableIDs(vars), explicit: explicit}
}

func substitute(typ *types.Type, replacements map[types.ID]*types.Type) *types.Type {
	return types.Substitute(typ, replacements)
}
