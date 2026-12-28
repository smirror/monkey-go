package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// A receiver or callable needs a constructor before we can check its use.
// Keep the affected variables shared until calls supply enough information.
func (c *checker) needShape(t *types.Type) {
	if t.Kind() != types.Variable || c.solver.IsRigid(t.ID()) {
		return
	}
	if c.requiredShapes == nil {
		c.requiredShapes = make(map[types.ID]bool)
	}
	c.requiredShapes[t.ID()] = true
}

func (c *checker) needElements(t *types.Type) {
	for _, v := range types.FreeVariables(t) {
		c.needShape(v)
	}
}

// Keep element types polymorphic unless the operation also requires them.
type inputKey struct {
	parameter *ast.Identifier
	elements  bool
}

func (c *checker) learnShapes() {
	if len(c.requiredShapes) == 0 {
		return
	}
	analysis := c.result.Analysis
	for name, id := range analysis.Declarations {
		if analysis.Bindings[id].Kind == semantic.ParameterBinding {
			c.learnParameter(name, c.nodes[name])
		}
	}
}

func (c *checker) learnParameter(name *ast.Identifier, t *types.Type) {
	key := inputKey{name, t.Kind() != types.Variable}
	if c.inputShapes[key] != nil {
		return
	}
	for id := range types.FreeVariables(t) {
		if !c.requiredShapes[id] {
			continue
		}
		actual := c.solver.Resolve(t)
		if actual.Kind() != types.Variable {
			c.inputShapes[key] = actual
		}
		return
	}
}

// Transfer only evidence from the call. Rebuild the descriptor from the
// current declarations so rejected passes cannot leak nominal identities.
func (c *checker) inferredParameter(param *ast.Identifier) *types.Type {
	if input := c.inputShapes[inputKey{param, true}]; input != nil {
		return c.parameterShape(input, true)
	}
	if input := c.inputShapes[inputKey{param, false}]; input != nil {
		return c.parameterShape(input, false)
	}
	return nil
}

func (c *checker) importedInput(t *types.Type) *types.Type {
	if ns := c.moduleImports[t.ID()]; ns != nil {
		return ns
	}
	if t.NominalIdentity() == "" || !types.Concrete(t) {
		return nil
	}
	for _, ns := range c.moduleImports {
		if ns.ExposesNominal(t) {
			return t
		}
	}
	return nil
}

func (c *checker) parameterShape(t *types.Type, elements bool) *types.Type {
	if imported := c.importedInput(t); imported != nil {
		return imported
	}
	switch t.Kind() {
	case types.Function:
		params := t.Parameters()
		for i := range params {
			params[i].Type = types.FreshVariable()
		}
		return functionType(params, types.FreshVariable())
	case types.Struct:
		return c.nominalShape(t.StructName(), t, elements)
	case types.Enum:
		return c.nominalShape(t.EnumName(), t, elements)
	case types.Defined:
		return c.declaredTypes[t.DefinedName()]
	case types.Natural, types.Integer, types.Float, types.Boolean, types.String, types.Range, types.None, types.Unit:
		return t
	default:
		return c.collectionShape(t, elements)
	}
}

func (c *checker) nominalShape(name string, t *types.Type, elements bool) *types.Type {
	if family := c.genericTypes[name]; family != nil {
		layout, _ := family.Apply(c.inputArguments(t, elements)...)
		return layout
	}
	return c.declaredTypes[name]
}

func (c *checker) collectionShape(t *types.Type, elements bool) *types.Type {
	if t.Kind() == types.Union {
		joined, _ := types.Join(c.inputArguments(t, true)...)
		return joined
	}
	args := c.inputArguments(t, elements)
	if t.Kind() == types.Tensor {
		if rank, known := t.SequenceRank(); known {
			layout, _ := types.FixedTensor(args[0], rank)
			return layout
		}
	}
	return construct(t.Kind(), args...)
}

func (c *checker) inputArguments(t *types.Type, elements bool) []*types.Type {
	args := t.Arguments()
	for i, a := range args {
		if elements && types.Concrete(a) {
			args[i] = c.parameterShape(a, true)
		} else {
			args[i] = types.FreshArgument(a)
		}
	}
	return args
}
