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
func (c *checker) generalize(node *ast.FunctionLiteral, id semantic.BindingID, typ *types.Type) {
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
		if _, polymorphic := c.schemes[captured]; polymorphic {
			continue
		}
		for v := range freeVariables(c.solver.Resolve(c.bindings[captured])) {
			delete(free, v)
		}
	}
	if len(free) == 0 {
		return
	}
	vars := make([]types.ID, 0, len(free))
	for id := range free {
		vars = append(vars, id)
	}
	slices.Sort(vars)
	s := scheme{typ: c.solver.Resolve(typ), vars: vars}
	c.schemes[id] = s
	c.rememberScheme(id, s)
}

func (c *checker) rememberScheme(id semantic.BindingID, s scheme) {
	c.result.Quantified[id] = slices.Clone(s.vars)
	for _, v := range s.vars {
		c.generalized[v] = true
	}
}

func freeVariables(typ *types.Type) map[types.ID]bool {
	result := make(map[types.ID]bool)
	collectVariables(typ, result)
	return result
}

func collectVariables(typ *types.Type, result map[types.ID]bool) {
	if typ == nil {
		return
	}
	if typ.Kind() == types.Variable {
		result[typ.ID()] = true
		return
	}
	for _, arg := range typ.Arguments() {
		collectVariables(arg, result)
	}
	for _, param := range typ.Parameters() {
		collectVariables(param.Type, result)
	}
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

func (s scheme) instantiate() *types.Type {
	replacements := make(map[types.ID]*types.Type, len(s.vars))
	for _, id := range s.vars {
		replacements[id] = types.FreshVariable()
	}
	return substitute(s.typ, replacements)
}

func substitute(typ *types.Type, replacements map[types.ID]*types.Type) *types.Type {
	if replacement := replacements[typ.ID()]; replacement != nil {
		return replacement
	}
	args := typ.Arguments()
	if len(args) == 0 {
		return typ
	}
	for i, arg := range args {
		args[i] = substitute(arg, replacements)
	}
	switch typ.Kind() {
	case types.Union:
		joined, _ := types.Join(args...)
		return joined
	case types.Function:
		params := typ.Parameters()
		for i, param := range params {
			params[i].Type = substitute(param.Type, replacements)
		}
		return functionType(params, args[0])
	default:
		return construct(typ.Kind(), args...)
	}
}
